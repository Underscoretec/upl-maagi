# Bug #443: Invoice Preview Fix — Progress Tracker

**Plan:** [PLAN.md](./PLAN.md)
**Proposal:** [`bug-443-invoice-preview-double-counting.md`](../../../../proposals/bug-fixes/bug-443-invoice-preview-double-counting.md)
**Started:** 2026-05-05
**Last updated:** 2026-05-05

---

## Overall Status

| Phase | Description | Status | Notes |
|:-----:|-------------|:------:|-------|
| 1 | Fix double-counting + ProratedBaseRent | Done | 3 previously failing tests now pass |
| 2 | Add arrears to preview | Done | Arrears line from overdue payments |
| 3 | Add penalties to preview | Done | Penalty line from late fees |
| 4 | i18n for descriptions | Done | EN + FR TOML keys added |
| 5 | API spec update | Done | New endpoint + schemas documented |

---

## Phase 1: Fix Double-Counting

| Task | Status | Notes |
|------|:------:|-------|
| 1.1 Add `ProratedBaseRent(month)` to Lease | Done | Returns MonthlyRent, prorated for partial months |
| 1.2 Fix rent line in invoice preview | Done | `CalculateMonthlyPayment` → `ProratedBaseRent` |
| 1.3 Verify existing tests pass | Done | All 3 pass: Bug443, multi-fee, no-fees |

---

## Phase 2: Add Arrears

| Task | Status | Notes |
|------|:------:|-------|
| 2.1 Add paymentRepo dependency | Done | Already on LeaseService |
| 2.2 Query overdue payments | Done | `FindByLease` + filter by status/date |
| 2.3 Create arrears line item | Done | Category "arrears", sums unpaid balances |
| 2.4 Add ArrearsAmount to response | Done | New field on LeaseMonthlyInvoicePreview |
| 2.5 Unit test: with arrears | Done | 2 overdue (1 partial) → correct sum |
| 2.6 Unit test: no arrears | Done | All paid → no arrears line |

---

## Phase 3: Add Penalties

| Task | Status | Notes |
|------|:------:|-------|
| 3.1 Extract penalties from overdue | Done | Sums LateFeeAmount where LateFeeApplied |
| 3.2 Create penalties line item | Done | Category "penalty" |
| 3.3 Add PenaltiesAmount to response | Done | New field on LeaseMonthlyInvoicePreview |
| 3.4 Unit test: with penalties | Done | Late fee → penalty line |
| 3.5 Unit test: no penalties | Done | No late fees → no penalty line |

---

## Phase 4: i18n

| Task | Status | Notes |
|------|:------:|-------|
| 4.1 Add i18n keys (EN + FR) | Done | ArrearsLineItemDescription, PenaltiesLineItemDescription |
| 4.2 Use i18n in preview service | Done | Uses i18n.T for all line descriptions |

---

## Phase 5: API Spec

| Task | Status | Notes |
|------|:------:|-------|
| 5.1 Add endpoint to paths/rental.yaml | Done | GET /rental/leases/{id}/invoice-preview |
| 5.2 Add schemas | Done | LeaseMonthlyInvoicePreview + InvoiceLineItem |
| 5.3 Add $ref to openapi.yaml | Done | |

---

## Test Results

```
=== RUN   TestLeaseService_GetLeaseMonthlyInvoicePreview_ComputesRentAndFees
--- PASS (rent=500k, fees=25k+20k+10k, maintenance=15k, total=570k)

=== RUN   TestLeaseService_InvoicePreview_NoRecurringFees
--- PASS (rent=675k, no fees, total=675k)

=== RUN   TestLeaseService_InvoicePreview_Bug443_Reproduction
--- PASS (rent=675k, maintenance=15k, total=690k — was 705k before fix)

=== RUN   TestLeaseService_InvoicePreview_WithArrears
--- PASS (arrears=800k from 2 overdue, rent=500k, total=1.3M)

=== RUN   TestLeaseService_InvoicePreview_WithPenalties
--- PASS (penalty=25k, rent=500k, total=525k)

=== RUN   TestLeaseService_InvoicePreview_ArrearsAndPenalties
--- PASS (arrears=500k + penalty=25k + rent=500k, total=1.025M)

=== RUN   TestLeaseService_InvoicePreview_NoArrears
--- PASS (all paid, rent=500k, total=500k, arrears=0, penalties=0)
```

---

## Decision Log

| Date | Phase | Decision | Reason |
|------|:-----:|----------|--------|
| 2026-05-05 | All | Option B — align with assembler | Preview should match invoice PDF (arrears + penalties visible) |
| 2026-05-05 | 1 | ProratedBaseRent as public method on Lease | Reuses existing private proration helpers |

---

## Files Created/Modified

| File | Action | Phase |
|------|--------|:-----:|
| `internal/modules/rental/domain/lease.go` | Added `ProratedBaseRent(month)` | 1 |
| `internal/modules/rental/application/services/invoice_preview_service.go` | Fixed rent line, added arrears + penalties | 1, 2, 3 |
| `internal/modules/rental/application/services/invoice_preview_service_test.go` | Fixed 3 tests + added 4 new tests | 1, 2, 3 |
| `internal/shared/i18n/messages/en.toml` | Added ArrearsLineItemDescription, PenaltiesLineItemDescription | 4 |
| `internal/shared/i18n/messages/fr.toml` | French translations | 4 |
| `docs/api/paths/rental.yaml` | Added invoice-preview endpoint | 5 |
| `docs/api/components/schemas/rental.yaml` | Added LeaseMonthlyInvoicePreview + InvoiceLineItem schemas | 5 |
| `docs/api/openapi.yaml` | Added $ref for invoice-preview path | 5 |
