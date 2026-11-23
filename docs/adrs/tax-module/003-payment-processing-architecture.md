# ADR-003: Payment Processing Architecture

**Status:** Accepted  
**Date:** 2025-08-13  
**Deciders:** Claude Code Development Team  

## Context

The tax module needs to handle complex payment scenarios including installment payments, late payments with penalties, payment reconciliation, and integration with the existing financial module. The system must support both scheduled installments and ad-hoc payments across multiple currencies and payment methods.

## Decision

We will implement a **comprehensive payment processing architecture** with the following components:

### 1. Payment Domain Models

#### TaxPayment
```go
type TaxPayment struct {
    // Core payment information
    TaxAccountID     ID
    InstallmentID    *ID  // Optional - can be standalone payment
    Amount           Money
    PaymentMethod    PaymentMethod
    PaymentDate      time.Time
    
    // Period coverage
    TaxYear          int
    Quarter          *int  // Optional for annual payments
    
    // Status and reconciliation
    Status           PaymentStatus
    IsLate           bool
    DaysLate         int
    PenaltyApplied   Money
    BankReference    string
    IsReconciled     bool
    ReceiptNumber    string
}
```

#### TaxInstallment
```go
type TaxInstallment struct {
    TaxAccountID     ID
    TaxYear          int
    Quarter          int
    DueDate          time.Time
    Amount           Money
    
    // Payment tracking
    Status           InstallmentStatus
    PaidAmount       Money
    PaidDate         *time.Time
    PaymentID        *ID
    
    // Penalties and reminders
    IsOverdue        bool
    DaysOverdue      int
    PenaltyAmount    Money
    RemindersSent    int
}
```

### 2. Payment Processing Workflows

#### Standard Payment Flow
1. **Payment Creation**: Validate payment details and tax account
2. **Installment Linking**: Associate with specific installment if applicable
3. **Penalty Calculation**: Apply late fees based on country configuration
4. **Status Updates**: Update installment and account statuses
5. **Financial Integration**: Create corresponding financial transactions
6. **Notifications**: Generate payment confirmations and receipts

#### Bulk Payment Processing
1. **Batch Validation**: Validate all payments in batch
2. **Partial Success Handling**: Process successful payments, report failures
3. **Transaction Integrity**: Ensure data consistency across operations
4. **Summary Reporting**: Provide detailed results for each payment

### 3. Penalty Calculation Strategy

#### Late Payment Penalties
- **Grace Period**: Country-specific grace period (5-30 days)
- **Penalty Rate**: Monthly rates (2-10% depending on country)
- **Maximum Cap**: 50% of original amount across all countries
- **Calculation**: `(originalAmount * penaltyRate * monthsLate)`

#### Implementation
```go
func (tp *TaxPayment) MarkAsLate(daysLate int, penaltyRate float64) {
    tp.IsLate = true
    tp.DaysLate = daysLate
    
    monthsLate := float64(daysLate) / 30.0
    penaltyAmount := int64(float64(tp.Amount.Amount) * penaltyRate * monthsLate)
    
    tp.PenaltyApplied = Money{
        Amount:   penaltyAmount,
        Currency: tp.Amount.Currency,
    }
}
```

### 4. Payment Methods Support
- **Bank Transfer**: Primary method for large payments
- **Mobile Money**: Popular in West Africa (Orange Money, MTN Money)
- **Cash**: For in-person payments at tax offices
- **Online**: Credit/debit cards for digital payments
- **Check**: Traditional method for institutional payments

### 5. Reconciliation Process
- **Manual Reconciliation**: Admin can mark payments as reconciled
- **Bank Reference Tracking**: Store external bank references
- **Audit Trail**: Track all reconciliation activities
- **Status Updates**: Mark payments as reconciled with timestamps

### 6. Integration with Financial Module
- **Payment Events**: Publish domain events for financial tracking
- **Transaction Creation**: Create corresponding financial transactions
- **Revenue Recognition**: Track tax revenue by country and period
- **Reporting Integration**: Provide data for financial reports

## Consequences

### Positive
- ✅ **Comprehensive**: Handles all payment scenarios
- ✅ **Flexible**: Supports multiple payment methods and currencies
- ✅ **Accurate**: Proper penalty calculations per country
- ✅ **Auditable**: Complete payment history and reconciliation
- ✅ **Integrated**: Works seamlessly with financial module
- ✅ **Scalable**: Can handle bulk payments efficiently

### Negative
- ❌ **Complexity**: Complex penalty calculation logic
- ❌ **Performance**: Bulk payments require careful optimization
- ❌ **Dependencies**: Relies on financial module integration

## Implementation Details

### Payment Service Methods
```go
type TaxPaymentService interface {
    ProcessPayment(ctx context.Context, request *ProcessPaymentRequest) (*TaxPayment, error)
    ProcessBulkPayments(ctx context.Context, requests []*ProcessPaymentRequest) ([]*TaxPayment, error)
    ReconcilePayment(ctx context.Context, paymentID ID, bankReference string, reconciledBy ID) error
    GetPaymentsByAccount(ctx context.Context, accountID ID) ([]*TaxPayment, error)
    GetPaymentSummary(ctx context.Context, accountID ID, taxYear int) (*PaymentSummary, error)
}
```

### Error Handling
- Validation errors for invalid payment data
- Business rule violations (e.g., suspended accounts)
- Integration failures with financial module
- Partial failure handling in bulk operations

### Performance Considerations
- Batch processing for bulk payments
- Async processing for non-critical operations
- Database optimizations for payment queries
- Caching for frequently accessed data

## Alternatives Considered

1. **Simple payment recording**: Rejected due to complex business rules
2. **External payment service**: Rejected due to tight integration needs
3. **Event-driven async processing**: Considered for future enhancement

## Related ADRs
- ADR-001: Tax Module Architecture
- ADR-002: Country Configuration Strategy
- ADR-004: Tax Compliance and Reporting