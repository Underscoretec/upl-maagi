# Financial Workflows and Transaction Management

> **Status note (2026-09-21):** The state-machine-based **payment workflow** described below
> (`PaymentWorkflow` aggregate, workflow repository, the payment-gateway orchestrator, and the
> Stripe/Orange/Wave gateway flows) was **partially built and is currently dormant** — the
> orchestrator was never implemented, `PaymentService` does not drive it, the workflow repository is
> mocked in production, and `financial.payment_workflows` has no table. Payments today post to the
> **direct event-driven ledger**, not through this state machine. The **go-forward design** for real
> mobile-money integration (Wave + Orange Money) and how asynchronous settlement interacts with the
> direct ledger is captured in
> **[`docs/proposals/architecture/mobile-money/mobile-money-integration-wave-orange.md`](../proposals/architecture/mobile-money/mobile-money-integration-wave-orange.md)**.
> Treat the sections below as original design intent, not current runtime behaviour.

## Overview

The MAAGI financial system provides a comprehensive transaction management platform designed specifically for West African real estate operations. The system combines state machine-based payment workflows with robust transaction management to handle property sales, rentals, and commission processing across multiple countries (Senegal, Côte d'Ivoire, Mali, Guinea).

## Architecture Overview

```mermaid
graph TB
    Client[Client Application] --> TxnService[Transaction Service]
    Client --> CommService[Commission Service]
    Client --> PayService[Payment Service]
    
    TxnService --> TxnRepo[(Transaction Repository)]
    CommService --> CommRepo[(Commission Repository)]
    PayService --> PayRepo[(Payment Repository)]
    
    PayService --> Orchestrator[Payment Workflow Orchestrator]
    Orchestrator --> WorkflowService[Workflow Service]
    Orchestrator --> PaymentGateways[Payment Gateways]
    
    WorkflowService --> WorkflowRepo[(Workflow Repository)]
    
    PaymentGateways --> Stripe[Stripe Gateway]
    PaymentGateways --> Orange[Orange Money Gateway]
    PaymentGateways --> Wave[Wave Gateway]
    PaymentGateways --> Bank[Bank Transfer Gateway]
    
    TxnService --> EventBus[Event Bus]
    CommService --> EventBus
    WorkflowService --> EventBus
```

## Core Components

### 1. Transaction Management

#### Transaction Service
The `TransactionService` manages the complete lifecycle of financial transactions in the system.

**Key Features:**
- Transaction creation and validation
- Status management with audit trails
- Commission calculation and approval
- Statistical reporting and analytics
- Auto-approval for small transactions

**Transaction States:**
- `pending` - Initial state after creation
- `active` - Transaction is being processed
- `completed` - Successfully processed
- `cancelled` - Cancelled by user or system
- `disputed` - Under dispute resolution
- `refunded` - Amount has been refunded

#### Transaction Lifecycle Example

```go
// Create a new property sale transaction
request := CreateTransactionRequest{
    TransactionType:  "property_sale",
    Description:      "Sale of Villa in Dakar",
    Amount:          Money{Amount: 50000000, Currency: "XOF"}, // 50M XOF
    ClientID:        buyerID,
    ClientName:      "John Doe",
    AgentID:         agentID,
    AgentName:       "Agent Smith",
    PropertyID:      propertyID,
    PropertyTitle:   "Villa Almadies",
    CommissionRate:  5.0, // 5% commission
    TaxRate:        18.0, // 18% VAT in Senegal
    Source:         "api",
}

transaction, err := transactionService.CreateTransaction(ctx, request, tenantID, userID)
```

### 2. Commission Management

#### Commission Service
The `CommissionService` handles all commission-related operations for real estate agents.

**Key Features:**
- Commission calculation based on transaction amounts
- Multi-tier approval workflows
- Payment tracking and reconciliation
- Bulk payment processing
- Auto-approval for amounts below threshold

**Commission States:**
- `pending` - Commission calculated but not approved
- `calculated` - Amount calculated and ready for approval
- `approved` - Approved for payment
- `paid` - Commission has been paid
- `cancelled` - Commission cancelled

#### Commission Workflow Example

```go
// Commission is automatically calculated when transaction completes
err := transactionService.CompleteTransaction(ctx, transactionID, userID, "Payment received")

// Commission can be approved manually or automatically
if transaction.CommissionAmount.Amount <= autoApproveThreshold {
    // Auto-approved
    err := transactionService.ApproveCommission(ctx, transactionID, systemUserID)
} else {
    // Manual approval required
    err := transactionService.ApproveCommission(ctx, transactionID, managerID)
}

// Mark as paid when payment is processed
err := transactionService.MarkCommissionPaid(ctx, transactionID, paymentID)
```

### 3. Payment Workflow System

#### State Machine Design

The payment workflow system uses a sophisticated state machine to handle different payment methods and their specific requirements:

```mermaid
stateDiagram-v2
    [*] --> Initiated
    
    Initiated --> Validating: validate
    Validating --> Processing: process
    Validating --> Failed: validation_failed
    
    Processing --> AwaitingAuth: requires_auth
    Processing --> Pending: async_processing
    Processing --> Completed: direct_completion
    Processing --> Failed: processing_failed
    
    AwaitingAuth --> Completed: auth_success
    AwaitingAuth --> Failed: auth_failed
    AwaitingAuth --> Expired: timeout
    
    Pending --> Completed: confirmation
    Pending --> Failed: declined
    Pending --> Expired: timeout
    
    Failed --> Processing: retry
    Failed --> Cancelled: cancel
    
    Completed --> [*]
    Cancelled --> [*]
    Expired --> [*]
    
    Failed --> Failed: max_retries_reached
```

#### Workflow Types

The system supports different workflow types based on payment method and amount:

1. **Standard Card** - Basic card payments under threshold
2. **High-Value Card** - Card payments requiring additional authorization
3. **Orange Money** - Mobile money with USSD/QR code
4. **Wave** - Wave mobile payments
5. **Bank Transfer** - Traditional bank transfers

#### Payment Method Specific Flows

##### Card Payment Flow
```go
// Standard card payment (under 50,000 XOF)
1. Initiated → Validating (validate card details)
2. Validating → Processing (process with Stripe)
3. Processing → Completed (direct completion)

// High-value card payment (over 100,000 XOF)  
1. Initiated → Validating (validate card details)
2. Validating → Processing (process with Stripe)
3. Processing → AwaitingAuth (3DS challenge required)
4. AwaitingAuth → Completed (3DS success)
```

##### Orange Money Flow
```go
1. Initiated → Validating (validate phone number)
2. Validating → Processing (initiate Orange Money request)
3. Processing → Pending (wait for USSD confirmation)
4. Pending → Completed (user confirms payment)
```

##### Bank Transfer Flow
```go
1. Initiated → Validating (validate account details)
2. Validating → Processing (initiate transfer)
3. Processing → Pending (awaiting bank clearing)
4. Pending → Completed (funds cleared - typically 1-3 business days)
```

### 4. Payment Workflow Orchestrator

The `PaymentWorkflowOrchestrator` coordinates payment processing with workflow management:

```go
// Process payment with workflow
paymentResponse, workflow, err := orchestrator.ProcessPaymentWithWorkflow(
    ctx,
    paymentRequest,
    tenantID,
    workflowOptions,
)

// The orchestrator:
// 1. Initiates the payment
// 2. Creates appropriate workflow type
// 3. Executes payment method-specific steps
// 4. Handles retries and failures
// 5. Publishes events for monitoring
```

## Event-Driven Architecture

The system publishes domain events for real-time monitoring and integration:

### Transaction Events
- `transaction.created` - New transaction created
- `transaction.status_changed` - Status updated
- `transaction.completed` - Transaction completed
- `commission.calculated` - Commission calculated
- `commission.approved` - Commission approved
- `commission.paid` - Commission paid

### Workflow Events
- `workflow.initiated` - Workflow started
- `workflow.state_changed` - State transition
- `workflow.completed` - Workflow completed
- `workflow.failed` - Workflow failed
- `workflow.expired` - Workflow timed out

### Payment Events
- `payment.initiated` - Payment started
- `payment.processing` - Payment being processed
- `payment.completed` - Payment successful
- `payment.failed` - Payment failed
- `payment.refunded` - Payment refunded

## Configuration and Business Rules

### Transaction Configuration
```go
TransactionConfig{
    DefaultCommissionRate:    5.0,    // 5% default commission
    CommissionDueDays:       30,      // Commission due in 30 days
    AutoApproveThreshold:    50000,   // Auto-approve under 50K XOF
    RequireApprovalAbove:    100000,  // Manual approval over 100K XOF
    MaxCommissionRate:       15.0,    // Maximum 15% commission
    EnableAutoCalculation:   true,    // Enable automatic calculations
}
```

### Workflow Configuration
```go
WorkflowConfig{
    DefaultTimeout: 30 * time.Minute, // Default workflow timeout
    DefaultRetries: 3,                // Default retry attempts
}

WorkflowOptions{
    TimeoutDuration: 45 * time.Minute, // Custom timeout
    MaxRetries:      5,                 // Custom retry limit
    Priority:        8,                 // High priority
}
```

### Commission Configuration
```go
CommissionConfig{
    DefaultDueDays:        30,      // Commission payment due in 30 days
    AutoApproveThreshold: 50000,    // Auto-approve under 50K XOF
    MaxCommissionRate:    15.0,     // Maximum commission rate
    EnableAutoCalculation: true,    // Enable auto-calculations
}
```

## Integration Examples

### Creating a Property Sale Transaction

```go
// 1. Create the transaction
request := CreateTransactionRequest{
    TransactionType: "property_sale",
    Description:    "Villa sale in Almadies, Dakar",
    Amount:         Money{Amount: 75000000, Currency: "XOF"}, // 75M XOF
    ClientID:       buyerID,
    ClientName:     "Amadou Ba",
    AgentID:        agentID,
    AgentName:      "Fatou Diop",
    PropertyID:     propertyID,
    PropertyTitle:  "Villa Almadies 4BR",
    CommissionRate: 5.0,
    TaxRate:       18.0,
    ContractID:    &contractID,
    Source:        "web_portal",
}

transaction, err := transactionService.CreateTransaction(ctx, request, tenantID, userID)

// 2. Process payment with workflow
paymentRequest := PaymentRequest{
    Amount:        transaction.Amount,
    Description:   transaction.Description,
    PayerID:       transaction.ClientID,
    PayeeID:       agencyID,
    PaymentMethod: PaymentMethodCard,
    Provider:      "stripe",
    PaymentType:   PaymentTypeRent,
}

paymentResponse, workflow, err := orchestrator.ProcessPaymentWithWorkflow(
    ctx, paymentRequest, tenantID, nil)

// 3. Complete transaction when payment succeeds
err = transactionService.CompleteTransaction(ctx, transaction.ID, userID, 
    "Payment completed via " + paymentResponse.Payment.Provider)
```

### Processing Monthly Rent Collection

```go
// 1. Create rental payment transaction
request := CreateTransactionRequest{
    TransactionType: "rental_payment",
    Description:    "Monthly rent - December 2024",
    Amount:         Money{Amount: 150000, Currency: "XOF"},
    ClientID:       tenantID,
    ClientName:     "Marie Sow",
    AgentID:        agentID,
    AgentName:      "Ousmane Diallo",
    PropertyID:     propertyID,
    PropertyTitle:  "Apartment Medina 2BR",
    CommissionRate: 10.0, // Higher rate for rental management
    Source:        "recurring_billing",
}

// 2. Process with Orange Money (common in West Africa)
paymentRequest := PaymentRequest{
    Amount:        request.Amount,
    PayerPhone:    "+221771234567", // Senegal number
    PaymentMethod: PaymentMethodOrangeMoney,
    Provider:      "orange",
    PaymentType:   PaymentTypeRent,
}

// System handles Orange Money specific workflow:
// - Validates Senegalese phone number
// - Generates USSD code: #150*1*1*150000*RENT123#
// - Creates QR code for mobile app
// - Waits for user confirmation
// - Processes commission automatically if under threshold
```

### Bulk Commission Processing

```go
// Process monthly commission payments for all agents
unpaidCommissions, err := transactionService.GetUnpaidCommissions(ctx, tenantID)

var commissionIDs []ID
var totalAmount Money
for _, txn := range unpaidCommissions {
    if txn.CommissionStatus == CommissionStatusApproved {
        commissionIDs = append(commissionIDs, txn.ID)
        totalAmount.Amount += txn.CommissionAmount.Amount
    }
}

// Create bulk payment
bulkPaymentRequest := PaymentRequest{
    Amount:        totalAmount,
    Description:   fmt.Sprintf("Commission payment for %d agents", len(commissionIDs)),
    PaymentMethod: PaymentMethodBankTransfer,
    Provider:      "bank",
    PaymentType:   PaymentTypeCommission,
}

// Process bulk payment
paymentResponse, err := paymentService.InitiatePayment(ctx, bulkPaymentRequest, tenantID)

// Mark all commissions as paid
for _, commissionID := range commissionIDs {
    err := transactionService.MarkCommissionPaid(ctx, commissionID, paymentResponse.Payment.ID)
}
```

## Error Handling and Recovery

### Retry Mechanisms

The system implements sophisticated retry logic for failed operations:

```go
// Workflows support automatic retries with exponential backoff
if workflow.CanRetry() && workflow.TotalRetries < workflow.MaxRetries {
    retryDelay := time.Duration(math.Pow(2, float64(workflow.TotalRetries))) * time.Second
    err := orchestrator.RetryFailedWorkflow(ctx, workflow.ID, retryDelay)
}
```

### Timeout Handling

```go
// Workflows have configurable timeouts
workflow := NewPaymentWorkflow(
    paymentID, 
    tenantID, 
    "orange_money",
    15*time.Minute, // Orange Money typically needs 15 minutes for user confirmation
    3, // Max 3 retries
    5, // Medium priority
)

// System automatically expires workflows that exceed timeout
if workflow.IsExpired() {
    err := workflowService.ExpireWorkflow(ctx, workflow.ID)
    // Publishes workflow.expired event
}
```

### Failure Recovery

```go
// Failed payments can be analyzed and recovered
failedPayments, err := paymentRepo.GetFailedPayments(ctx, tenantID, 100)

for _, payment := range failedPayments {
    workflow, err := workflowService.GetWorkflowByPayment(ctx, payment.ID)
    
    // Determine if retry is possible
    if workflow.CanRetry() && isRetryableError(payment.FailureReason) {
        err := orchestrator.RetryFailedWorkflow(ctx, workflow.ID, 0)
    } else {
        // Manual intervention required
        err := orchestrator.CancelWorkflow(ctx, workflow.ID, 
            "Manual review required: " + payment.FailureReason)
    }
}
```

## Monitoring and Observability

### Metrics and KPIs

The system tracks important business metrics:

```go
// Transaction metrics
stats, err := transactionService.GetTransactionStats(ctx, tenantID, 
    time.Now().AddDate(0, -1, 0), time.Now())

fmt.Printf("Monthly Stats:")
fmt.Printf("- Total Transactions: %d", stats.TotalTransactions)
fmt.Printf("- Total Value: %s", formatMoney(stats.TotalValue))
fmt.Printf("- Success Rate: %.2f%%", stats.SuccessRate)
fmt.Printf("- Avg Commission Rate: %.2f%%", stats.AvgCommissionRate)

// Commission metrics
commissionStats, err := commissionService.GetCommissionStats(ctx, tenantID,
    time.Now().AddDate(0, -1, 0), time.Now())

fmt.Printf("Commission Stats:")
fmt.Printf("- Total Commissions: %s", formatMoney(commissionStats.TotalCommissions))
fmt.Printf("- Paid Commissions: %s", formatMoney(commissionStats.PaidCommissions))
fmt.Printf("- Outstanding: %s", formatMoney(commissionStats.UnpaidCommissions))
```

### Event Monitoring

```go
// Subscribe to critical events for monitoring
eventBus.Subscribe("payment.failed", func(event DomainEvent) {
    paymentFailedEvent := event.(PaymentFailedEvent)
    
    // Alert if failure rate is high
    if shouldAlert(paymentFailedEvent) {
        alertManager.SendAlert(AlertConfig{
            Type:    "payment_failure",
            Message: fmt.Sprintf("Payment failed: %s", paymentFailedEvent.FailureReason),
            Severity: "high",
        })
    }
})

eventBus.Subscribe("workflow.expired", func(event DomainEvent) {
    workflowExpiredEvent := event.(WorkflowExpiredEvent)
    
    // Track expired workflows for optimization
    metrics.Increment("workflow.expired", map[string]string{
        "payment_method": determinePaymentMethod(workflowExpiredEvent.PaymentID),
        "tenant_id":     workflowExpiredEvent.TenantID.String(),
    })
})
```

## Security and Compliance

### Data Protection
- All sensitive financial data is encrypted at rest and in transit
- PCI DSS compliance for card payment processing
- Personal data handling compliant with local privacy regulations

### Audit Trail
- Complete transaction history with immutable audit logs
- All status changes tracked with user attribution
- Automated compliance reporting for regulatory requirements

### Access Control
- Role-based access control (RBAC) for all operations
- Multi-tenant isolation ensures data security
- API rate limiting and authentication required

## Performance Considerations

### Scalability
- Asynchronous event processing for high throughput
- Database sharding by tenant for horizontal scaling
- Caching layer for frequently accessed data

### Optimization
- Bulk operations for commission processing
- Lazy loading of related entities
- Connection pooling for database efficiency
- Background jobs for heavy computational tasks

## Conclusion

The MAAGI financial workflows and transaction management system provides a robust, scalable foundation for real estate financial operations in West Africa. With support for multiple payment methods, comprehensive commission management, and event-driven architecture, the system can handle the complex requirements of modern real estate businesses while maintaining high performance and reliability.

The state machine-based approach ensures consistent behavior across different payment methods, while the comprehensive test coverage (100% pass rate) provides confidence in system reliability. The event-driven architecture enables real-time monitoring and easy integration with external systems.

For implementation details, refer to the source code in `/internal/modules/financial/` and the comprehensive test suites that demonstrate usage patterns and best practices.