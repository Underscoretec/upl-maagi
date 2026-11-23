# Bug #443: Invoice Preview Fix — Implementation Plan

**Status**: Approved
**Date created**: 2026-05-05
**Source proposal**: [`docs/proposals/bug-fixes/bug-443-invoice-preview-double-counting.md`](../../../../proposals/agency/bug-443-invoice-preview-double-counting.md)
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines**: [`CLAUDE-API-GUIDELINES.md`](../../../../CLAUDE-API-GUIDELINES.md)

---

## 1. Overview

The invoice preview endpoint (`GET /rental/leases/:id/invoice-preview`) double-counts all recurring fees. The fix aligns it with the rental invoice assembler (`rental_invoice_assembler.go`) which already handles rent, fees, arrears, and penalties correctly.

**Option B (recommended)** from the proposal: rewrite the preview to match the assembler's logic.

---

## 2. Engineering Principles

- All changes backed by passing tests (3 existing failing tests + new arrears/penalty tests)
- Follow DDD layering and existing coding patterns
- Use `presentation.SendSuccessResponse()` for API responses
- Use `domain.Money` — never hardcode currency conversions
- No database migrations needed (reads from existing `rent_payments` table)

---

## 3. Phases

### Phase 1: Fix double-counting + add ProratedBaseRent (backend)

**Goal:** Use `lease.MonthlyRent` (base rent only) for the rent line item instead of `CalculateMonthlyPayment` (rent + all fees). Add a domain method for partial-month proration.

| Task | File | Action |
|------|------|--------|
| 1.1 Add `ProratedBaseRent(month)` to Lease domain | `internal/modules/rental/domain/lease.go` | New public method — returns `MonthlyRent` prorated for partial months (move-in/move-out), full amount otherwise |
| 1.2 Fix rent line in invoice preview | `internal/modules/rental/application/services/invoice_preview_service.go` | Line 93: replace `lease.CalculateMonthlyPayment(monthStart)` with `lease.ProratedBaseRent(monthStart)` |
| 1.3 Verify existing tests pass | `invoice_preview_service_test.go` | 3 tests should now pass (Bug443 reproduction, multi-fee, no-fees baseline) |

### Phase 2: Add arrears to preview (backend)

**Goal:** Include overdue payments as an "Arrears" line item, matching the rental invoice assembler's `buildLineItems` logic.

| Task | File | Action |
|------|------|--------|
| 2.1 Add `paymentRepo` dependency to preview | `invoice_preview_service.go` | Use existing `LeaseService.paymentRepo` to query overdue payments |
| 2.2 Query overdue payments before billing month | `invoice_preview_service.go` | Call `paymentRepo.FindByLease(ctx, leaseID, tenantID)`, filter `status IN (overdue, pending) AND due_date < monthStart` |
| 2.3 Create arrears line item | `invoice_preview_service.go` | Sum overdue `AmountDue - AmountPaid`, create line with category `"arrears"`, description `"Impayés [date range]"` |
| 2.4 Add `ArrearsAmount` to preview response | `invoice_preview_service.go` | Add `ArrearsAmount domain.Money` field to `LeaseMonthlyInvoicePreview` |
| 2.5 Unit test for arrears | `invoice_preview_service_test.go` | Test: 2 overdue payments → arrears line with correct sum |
| 2.6 Unit test for no arrears | `invoice_preview_service_test.go` | Test: all payments current → no arrears line |

### Phase 3: Add penalties to preview (backend)

**Goal:** Include late fees from overdue payments as a separate "Penalties" line item.

| Task | File | Action |
|------|------|--------|
| 3.1 Extract penalties from overdue payments | `invoice_preview_service.go` | Sum `LateFeeAmount` from overdue payments where `LateFeeApplied == true` |
| 3.2 Create penalties line item | `invoice_preview_service.go` | Line with category `"penalty"`, description `"Pénalités de retard"` |
| 3.3 Add `PenaltiesAmount` to preview response | `invoice_preview_service.go` | Add `PenaltiesAmount domain.Money` field |
| 3.4 Unit test for penalties | `invoice_preview_service_test.go` | Test: overdue payment with late fee → penalty line |
| 3.5 Unit test: penalties only when applied | `invoice_preview_service_test.go` | Test: overdue payment without late fee → no penalty line |

### Phase 4: i18n for line item descriptions (backend)

**Goal:** Use i18n keys for arrears and penalty descriptions (already have the pattern from the rent line).

| Task | File | Action |
|------|------|--------|
| 4.1 Add i18n keys for arrears/penalties | `internal/shared/i18n/messages/` | Keys: `ArrearsLineItemDescription`, `PenaltiesLineItemDescription` (EN + FR TOML) |
| 4.2 Use i18n in preview service | `invoice_preview_service.go` | Replace hardcoded strings with `i18n.T(lang, key, params)` |

### Phase 5: Update API spec (docs)

| Task | File | Action |
|------|------|--------|
| 5.1 Update invoice preview response schema | `docs/api/components/schemas/rental.yaml` | Add `arrears_amount`, `penalties_amount` to response; update `InvoiceLineItem` with `arrears` and `penalty` categories |
| 5.2 Update path description | `docs/api/paths/rental.yaml` | Note that preview now includes arrears and penalties |

---

## 4. Dependency Graph

```
Phase 1 (fix double-counting) → Phase 2 (arrears) → Phase 3 (penalties)
                                                          ↓
Phase 4 (i18n) ← depends on Phases 2+3
Phase 5 (API spec) ← depends on all above
```

Phases 1-3 are sequential (each builds on the previous). Phase 4 can be merged into Phase 2+3. Phase 5 is final.

---

## 5. Estimated Effort

| Phase | Description | Effort |
|:-----:|-------------|:------:|
| 1 | Fix double-counting + ProratedBaseRent | 30 min |
| 2 | Add arrears to preview | 45 min |
| 3 | Add penalties to preview | 30 min |
| 4 | i18n for new descriptions | 15 min |
| 5 | API spec update | 15 min |
| **Total** | | **~2.5h** |

---

## 6. Key Files

| File | Action | Phase |
|------|--------|:-----:|
| `internal/modules/rental/domain/lease.go` | Add `ProratedBaseRent(month)` | 1 |
| `internal/modules/rental/application/services/invoice_preview_service.go` | Fix rent line, add arrears + penalties | 1, 2, 3 |
| `internal/modules/rental/application/services/invoice_preview_service_test.go` | Fix existing + add new tests | 1, 2, 3 |
| `internal/shared/i18n/messages/en.toml` | Add arrears/penalty keys | 4 |
| `internal/shared/i18n/messages/fr.toml` | French translations | 4 |
| `docs/api/components/schemas/rental.yaml` | Update preview response schema | 5 |
| `docs/api/paths/rental.yaml` | Update endpoint description | 5 |
