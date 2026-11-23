# Bug #443: Invoice Preview Double-Counts Recurring Fees

**Date:** 2026-05-05
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Bug:** ethoscloud/maagi-agency-bugs#443
**Severity:** High (financial — incorrect amounts shown to users)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal — awaiting approval"). Evidence: invoice_preview_service.go:91 ProratedBaseRent, commit 8cc16a3a. Tracked in docs/BACKLOG.md §B. |

## Problem

The invoice preview endpoint `GET /rental/leases/:id/invoice-preview?month=YYYY-MM` double-counts all recurring fees, surcharges, and amenity fees. The rent line item includes fees bundled in, and then each fee is added again as a separate line item.

### Reproduction (dev, lease `1d402194-b5b4-49cd-a478-9154014b28db`)

| | Expected | Actual |
|--|:--------:|:------:|
| Base rent | 675,000 XOF | — |
| Rent line item | 675,000 | **690,000** (rent + maintenance) |
| Maintenance fee line | 15,000 | 15,000 |
| **Total** | **690,000** | **705,000** |

The 15,000 maintenance fee is counted twice: once inside the rent line (via `CalculateMonthlyPayment`) and once as a separate fee line.

### Scope of impact — only the invoice preview endpoint

The bug is **isolated to the invoice preview endpoint**. All other payment flows use the correct amount:

| UI / Flow | Data Source | Breakdown? | Correct? |
|-----------|-----------|:----------:|:--------:|
| Lease overview tab | `GET /leases/:id` → `monthly_rent` + `rental_conditions.fees` | Yes (separate fields from lease entity) | Yes |
| Payments tab table | `rent_payments.amount_due` (flat JSONB Money) | No (single combined amount) | Yes |
| Record Payment modal | `rent_payments.amount_due` from selected payment row | No (single amount, no decomposition) | Yes |
| Payment schedule generation | `lease.CalculateTotalMonthlyCharges()` → single `amount_due` | No | Yes |
| **Invoice preview** | **`GET /leases/:id/invoice-preview` → line items** | **Yes (decomposed into rent + fees)** | **No — double counts** |

The Record Payment modal shows a flat "Montant Dû" (e.g., 360,000 for a 350,000 + 10,000 lease) without line-item breakdown. This is correct and acceptable — the renter owes a total amount and doesn't need the decomposition when paying. The breakdown is only relevant for formal PDF invoices.

### Confirmed by tests

Three test cases in `invoice_preview_service_test.go` reproduce the bug:
- `TestLeaseService_InvoicePreview_Bug443_Reproduction` — exact production scenario (675k + 15k maintenance)
- `TestLeaseService_GetLeaseMonthlyInvoicePreview_ComputesRentAndFees` — lease with multiple fee types (recurring + parking + amenity)
- `TestLeaseService_InvoicePreview_NoRecurringFees` — baseline (no fees, passes currently)

---

## Root Cause

**File:** `internal/modules/rental/application/services/invoice_preview_service.go`, line 93

```go
rentForMonth := lease.CalculateMonthlyPayment(monthStart)  // returns base rent + ALL fees
```

`CalculateMonthlyPayment` calls `CalculateTotalMonthlyCharges()` which sums:
- Base rent (`MonthlyRent`)
- Structured recurring fees (`Fees.RecurringFees`)
- Pet surcharge, parking fee, storage fee
- Monthly amenity fees

This combined total is used as the unit price of the "Rent" line item. Then lines 105-168 loop over the exact same fees and add each one as a separate line item.

**Every fee type is double-counted:** recurring fees, parking, pet surcharge, storage, and amenity fees.

---

## Two Invoicing Code Paths

There are **two separate implementations** that build invoice line items, and only one is broken:

| Code path | File | Used by | Arrears? | Fee breakdown? | Correct? |
|-----------|------|---------|:--------:|:--------------:|:--------:|
| **Rental Invoice Assembler** | `documents/.../rental_invoice_assembler.go` | PDF invoice generation (Handlebars template) | Yes — "Impayés" line with date range | Yes — rent + charges as separate columns | **Yes** |
| **Invoice Preview Service** | `rental/.../invoice_preview_service.go` | `GET /leases/:id/invoice-preview` API | No | Yes — but uses `CalculateMonthlyPayment` (broken) | **No** |

The assembler (line 133) correctly passes `lease.MonthlyRent` and `recurringCharges` separately to `buildLineItems`, which:
- Scans all overdue payments and creates an "Impayés [month range]" arrears line (lines 260-293)
- Adds the current month with rent and charges as separate columns (lines 296-306)
- Accumulates late fee penalties

The invoice preview service should follow the same pattern.

## Proposed Fix

### Option A: Minimal fix (fix the rent line)

Change line 93 of `invoice_preview_service.go`:

```go
// Before (broken):
rentForMonth := lease.CalculateMonthlyPayment(monthStart)

// After (fixed):
rentForMonth := lease.MonthlyRent
```

This fixes the double-counting. Proration for partial months (move-in/move-out) would need a separate method since `isPartialMonth` is private on Lease. Add `ProratedBaseRent(month)` to the domain:

```go
func (l *Lease) ProratedBaseRent(forMonth time.Time) domain.Money {
    if l.isPartialMonth(forMonth) {
        daysInMonth := l.getDaysInMonth(forMonth)
        daysOccupied := l.getDaysOccupiedInMonth(forMonth)
        return domain.Money{
            Amount:   (l.MonthlyRent.Amount * int64(daysOccupied)) / int64(daysInMonth),
            Currency: l.MonthlyRent.Currency,
        }
    }
    return l.MonthlyRent
}
```

**Effort:** ~30 minutes. Does **not** add arrears or penalties to the preview.

### Option B: Align preview with assembler (recommended)

Rewrite the invoice preview service to use the same logic as the rental invoice assembler:
1. Use `lease.MonthlyRent` for the rent line (not `CalculateMonthlyPayment`)
2. Add arrears: query overdue `rent_payments` and include them as an "Arrears" line item
3. Add penalties: include late fees from overdue payments
4. Structure line items with rent/charges/penalties columns (matching the PDF template)

This makes the preview a true representation of what the generated invoice PDF will contain. The renter can see exactly what they owe and why.

```go
// Fetch overdue payments for arrears calculation
payments, _ := s.paymentRepo.FindByLease(ctx, lease.ID, tenantID)

// Build arrears line (if any overdue payments exist before this month)
for _, p := range payments {
    if (p.Status == "overdue" || p.Status == "pending") && p.DueDate.Before(monthStart) {
        arrearsAmount += p.AmountDue.Amount
    }
}
if arrearsAmount > 0 {
    items = append(items, InvoiceLineItem{
        Description: "Impayés (arrears)",
        UnitPrice:   domain.Money{Amount: arrearsAmount, Currency: currency},
        Category:    "arrears",
    })
}

// Current month: base rent line
items = append(items, InvoiceLineItem{
    Description: "Rent for " + monthKey,
    UnitPrice:   lease.MonthlyRent,  // base rent only
    Category:    "rent",
})

// Recurring fees as separate lines (same as current code, but no longer double-counted)
for _, fee := range lease.RentalConditions.Fees.RecurringFees { ... }
```

**Effort:** ~2 hours. Preview becomes a complete picture (rent + fees + arrears + penalties).

### Recommendation

**Option B** — the preview should match what the invoice PDF shows. If the preview doesn't include arrears, the agency can't verify the total before generating the invoice. And the renter should see penalties clearly separated from rent, not hidden inside a combined amount.

### Arrears and late fees in the invoice preview

The current invoice preview does **not** include arrears or late fees — it only shows what's due for the requested month. This is correct behavior for a "create invoice" preview. However, the proposal should clarify how these interact:

| Line item type | Source | Included in preview? | Double-counting risk? |
|----------------|--------|:--------------------:|:---------------------:|
| Base rent | `lease.MonthlyRent` | Yes (rent line) | No (after fix) |
| Recurring fees | `RentalConditions.Fees.RecurringFees` | Yes (separate lines) | **Yes (current bug)** — fixed by using MonthlyRent instead of CalculateMonthlyPayment |
| Legacy surcharges | Parking, pet, storage fees | Yes (separate lines) | **Yes (current bug)** — same fix |
| Amenity fees | `RentalConditions.AmenityFees` | Yes (separate lines) | **Yes (current bug)** — same fix |
| Late fees / penalties | `LeaseTerms.CalculateLateFee()` | No | No risk — calculated on the `RentPayment` entity when marked overdue, not in the preview |
| Arrears (past-due balance) | `rent_payments` with status overdue | No | No risk — arrears are tracked on payment records, not on the invoice preview |
| Maintenance charges | Completed work orders in the month | Yes (separate lines) | No — sourced from `maintenance_requests`, not from lease fees |

**Late fees** are applied when a `RentPayment` is marked overdue (via `payment.MarkAsOverdue(lateFee)` or `payment.ApplyLateFee(lateFee)`). They use `CalculateLateFee(rentAmount)` which takes the payment amount and computes the fee from `LeaseTerms.LateFeePercentage` (basis points) or `LeaseTerms.LateFeeAmount` (fixed). The `rentAmount` passed here is the **payment's** `AmountDue` — which is already the combined 690,000. This is correct because the late fee should be on the total owed, not just the base rent.

**Arrears** are tracked at the payment record level (`rent_payments.status = 'overdue'`) and surfaced through the account summary (Phase 1-3 of the arrears implementation). They are never included in the invoice preview because the preview is for creating a new invoice for a specific month, not for collecting past-due balances.

**No changes needed** for late fees or arrears — the bug is strictly in the invoice line-item decomposition.

### Effort

~30 minutes. One service file change + one domain method + update 3 test assertions.

---

## Files to Modify

### Option A (minimal)

| File | Change |
|------|--------|
| `internal/modules/rental/application/services/invoice_preview_service.go` | Line 93: use `lease.MonthlyRent` instead of `lease.CalculateMonthlyPayment(monthStart)` |
| `internal/modules/rental/domain/lease.go` | Add `ProratedBaseRent(month)` method for partial-month handling |
| `internal/modules/rental/application/services/invoice_preview_service_test.go` | Tests already written and failing — they will pass after the fix |

### Option B (recommended — align with assembler)

| File | Change |
|------|--------|
| `internal/modules/rental/application/services/invoice_preview_service.go` | Rewrite to use `lease.MonthlyRent` for rent line, add arrears from overdue `rent_payments`, add penalties |
| `internal/modules/rental/domain/lease.go` | Add `ProratedBaseRent(month)` method |
| `internal/modules/rental/application/services/invoice_preview_service_test.go` | Update existing tests + add tests for arrears and penalties in preview |
| `internal/modules/rental/domain/repositories.go` | Ensure `FindByLease` exists on `RentPaymentRepository` (already does) |
