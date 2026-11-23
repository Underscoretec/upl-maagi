# Bug: GetTotalOutstanding has no date range filter — inflates dashboard Outstanding metric

**Labels:** bug, backend  
**Priority:** High

## Problem

The `GET /api/v1/rental/payments/financial-summary` endpoint returns a `total_outstanding` value that is **not scoped to the requested date range**. This causes the HomePage dashboard to display an inflated "Outstanding" figure (e.g. F CFA 19,935,094,800 instead of a reasonable 30-day figure).

## Root Cause

In `internal/modules/rental/application/services/payment_service.go` (~line 395):

```go
func (s *PaymentService) GetFinancialSummary(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (map[string]interface{}, error) {
    totalCollected, err := s.paymentRepo.GetTotalCollected(ctx, tenantID, startDate, endDate) // ✅ date-filtered
    totalOutstanding, err := s.paymentRepo.GetTotalOutstanding(ctx, tenantID)                  // ❌ NO date filter
    // ...
}
```

`GetTotalCollected` correctly filters by `startDate`/`endDate`, but `GetTotalOutstanding` (in `rent_payment_repository.go` ~line 136) queries **all** pending/overdue/partial payments for the entire tenant with no date constraint:

```go
func (r *RentPaymentRepositoryImpl) GetTotalOutstanding(ctx context.Context, tenantID domain.ID) (domain.Money, error) {
    err := r.db.WithContext(ctx).
        Model(&rentalDomain.RentPayment{}).
        Where("tenant_id = ? AND status IN (?)", tenantID, []rentalDomain.PaymentStatus{
            rentalDomain.PaymentStatusPending,
            rentalDomain.PaymentStatusOverdue,
            rentalDomain.PaymentStatusPartial,
        }).
        Select(`SUM(
            CAST(amount_due->>'amount' AS BIGINT) +
            CAST(late_fee_amount->>'amount' AS BIGINT) -
            CAST(amount_paid->>'amount' AS BIGINT)
        ) as total_amount, ...`).
        // No date filter here ^^^
}
```

This sums every unpaid payment the tenant has ever had — including bulk-imported data — producing a massive all-time outstanding number.

## Impact

- The dashboard hero "Outstanding" metric and the Financial Overview card both displayed ~20 billion F CFA.
- The endpoint's two return values (`total_collected` and `total_outstanding`) use **different time scopes**, making them inconsistent and dangerous to combine in arithmetic.

## Proposed Fix

1. Add `startDate` and `endDate` parameters to `GetTotalOutstanding` in both the repository interface and implementation.
2. Filter by `due_date BETWEEN ? AND ?` (matching payments whose due date falls within the requested period).
3. Update `GetFinancialSummary` to pass the date range through.

### Files to change

| File | Change |
|------|--------|
| `internal/modules/rental/domain/repositories.go` | Update `GetTotalOutstanding` interface signature to accept `startDate, endDate time.Time` |
| `internal/modules/rental/infrastructure/repositories/rent_payment_repository.go` | Add `WHERE due_date BETWEEN ? AND ?` clause |
| `internal/modules/rental/application/services/payment_service.go` | Pass `startDate, endDate` to `GetTotalOutstanding` |
| `internal/modules/rental/application/services/test_mocks.go` | Update mock signature |
| `internal/modules/rental/presentation/handlers/settlement_handler_test.go` | Update mock signature |

## Frontend Workaround (already applied)

`HomePage.vue` now computes outstanding from date-filtered individual payments returned by `getPaymentsDueInRange` rather than using the summary endpoint's `total_outstanding`. This ensures the dashboard shows accurate 30-day outstanding figures regardless of the backend fix.
