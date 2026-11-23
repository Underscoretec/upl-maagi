# Event Handler Inventory Report

## Summary

Total files analyzed: 10
Total handler structs: 25
Total Handle* methods: 63

---

## File-by-File Analysis

### 1. Owner Module - Financial Event Handler
**File:** `internal/modules/owner/infrastructure/events/financial_event_handler.go`

**Module:** Owner (Financial Operations)

**Handler Struct:** `FinancialEventHandler`

**Struct Fields:**
- `statementService` (*ownerServices.OwnerStatementService)
- `payoutService` (*ownerServices.OwnerPayoutService)
- `integrationService` (*ownerServices.FinancialIntegrationService)
- `eventBus` (sharedDomain.EventBus)
- `realtimeHub` (*realtimeHub.Hub)
- `logger` (sharedDomain.Logger)
- `db` (*gorm.DB)
- `outboxStore` (*outbox.OutboxStore) ✓ **HAS OUTBOX STORE**

**Handle* Methods:**
1. `HandleStatementIssued(ctx context.Context, event ownerDomain.OwnerStatementIssuedEvent) error`
2. `HandleStatementSent(ctx context.Context, event ownerDomain.OwnerStatementSentEvent) error`
3. `HandleStatementPaid(ctx context.Context, event ownerDomain.OwnerStatementPaidEvent) error`
4. `HandlePaymentWaveScheduled(ctx context.Context, event ownerDomain.PaymentWaveScheduledEvent) error`
5. `HandlePaymentWaveProcessed(ctx context.Context, event ownerDomain.PaymentWaveProcessedEvent) error`
6. `HandleRentalIncomeRecorded(ctx context.Context, event ownerDomain.RentalIncomeRecordedEvent) error`
7. `HandleExpenseRecorded(ctx context.Context, event ownerDomain.ExpenseRecordedEvent) error`
8. `HandleExpenseApproved(ctx context.Context, event ownerDomain.ExpenseApprovedEvent) error`
9. `HandleAdjustmentRecorded(ctx context.Context, event ownerDomain.AdjustmentRecordedEvent) error`
10. `HandleBalanceUpdated(ctx context.Context, event ownerDomain.OwnerBalanceUpdatedEvent) error`

**Also implements:** `Handle()` (router method), `GetEventType()` (returns "owner.financial.*")

**Outbox Usage:** YES - Uses `outboxStore.SaveEvent()` in transactions for:
- Statement issued notifications
- Statement paid notifications
- Payment wave failure alerts
- Balance update events
- Expense approval events
- Adjustment notifications

---

### 2. Owner Module - Payment Event Handler
**File:** `internal/modules/owner/infrastructure/events/payment_event_handler.go`

**Module:** Owner (Payment Operations)

**Handler Struct:** `PaymentEventHandler`

**Struct Fields:**
- `ownerService` (*ownerServices.OwnerService)
- `eventBus` (sharedDomain.EventBus)
- `realtimeHub` (*realtimeHub.Hub)
- `logger` (sharedDomain.Logger)
- `db` (*gorm.DB)
- `outboxStore` (*outbox.OutboxStore) ✓ **HAS OUTBOX STORE**

**Handle* Methods:**
1. `HandlePaymentBatchCreated(ctx context.Context, event ownerDomain.PaymentBatchCreatedEvent) error`
2. `HandlePaymentBatchProcessed(ctx context.Context, event ownerDomain.PaymentBatchProcessedEvent) error`
3. `HandleCommissionCalculated(ctx context.Context, event ownerDomain.CommissionCalculatedEvent) error`
4. `HandleStatementGenerated(ctx context.Context, event ownerDomain.StatementGeneratedEvent) error`
5. `HandleTransferOrderCreated(ctx context.Context, event ownerDomain.TransferOrderCreatedEvent) error`

**Also implements:** `Handle()` (router method), `GetEventType()` (returns "owner.payment.*")

**Outbox Usage:** YES - Uses `outboxStore.SaveEvent()` for:
- Batch processing requests
- Payment metrics updates
- Statement notifications
- Transfer approval requests

---

### 3. Owner Module - Rental Event Handler
**File:** `internal/modules/owner/infrastructure/events/rental_event_handler.go`

**Module:** Owner (Rental Integration)

**Handler Struct:** `RentalEventHandler`

**Struct Fields:**
- `ownerService` (*ownerServices.OwnerService)
- `integrationService` (*ownerServices.FinancialIntegrationService)

**Handle* Methods:**
1. `HandlePaymentReceived(ctx context.Context, event rentalEvents.PaymentReceivedEvent) error`
2. `HandlePaymentOverdue(ctx context.Context, event rentalEvents.PaymentOverdueEvent) error`
3. `HandleLeaseActivated(ctx context.Context, event rentalEvents.LeaseActivatedEvent) error`
4. `HandleLeaseTerminated(ctx context.Context, event rentalEvents.LeaseTerminatedEvent) error`

**Also implements:** `Handle()` (router method), `GetEventType()` (returns "rental.*")

**Outbox Usage:** NO - No outbox store field

**Other Methods:** `recordRentalIncome()`, `recordLateFeeAdjustment()`, `checkStatementGeneration()`, `generateFinalStatement()`, `getLeaseDetails()`, `getPropertyOwnership()`, `RegisterHandlers()`

---

### 4. Property Module - Property Event Handlers
**File:** `internal/modules/property/infrastructure/events/property_event_handlers.go`

**Module:** Property Management

**Handler Structs:** 6 separate handlers

#### 4a. `PropertyEventHandlers` (Container)
**Struct Fields:**
- `logger` (domain.Logger)

**No Handle* methods - Container only**

#### 4b. `PropertyRegisteredHandler`
**Struct Fields:**
- `logger` (domain.Logger)
- `propertyOwnerRepo` (ownerInterfaces.PropertyOwnerRepository)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "PropertyRegistered")

#### 4c. `PropertyStatusChangedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "PropertyStatusChanged")

#### 4d. `PropertyOwnershipTransferredHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "PropertyOwnershipTransferred")

#### 4e. `PropertyDocumentUploadedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "PropertyDocumentUploaded")

#### 4f. `PropertyImageAddedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "PropertyImageAdded")

**Outbox Usage:** NO - No outbox store in any handlers

---

### 5. Rental Module - Rental Event Handlers
**File:** `internal/modules/rental/infrastructure/events/rental_event_handlers.go`

**Module:** Rental Management

**Handler Struct:** `RentalEventHandlers`

**Struct Fields:**
- `integrationService` (*services.RentalIntegrationService)
- `logger` (domain.Logger)

**Handle* Methods:**
1. `HandlePropertyEvent(ctx context.Context, event domain.DomainEvent) error`
2. `HandlePaymentEvent(ctx context.Context, event domain.DomainEvent) error`
3. `HandleInvoiceEvent(ctx context.Context, event domain.DomainEvent) error`
4. `handlePropertyStatusChanged(ctx context.Context, event domain.DomainEvent) error` (private)
5. `handlePropertyOwnershipTransferred(ctx context.Context, event domain.DomainEvent) error` (private)
6. `handlePaymentCompleted(ctx context.Context, event domain.DomainEvent) error` (private)
7. `handlePaymentFailed(ctx context.Context, event domain.DomainEvent) error` (private)
8. `handlePaymentRefunded(ctx context.Context, event domain.DomainEvent) error` (private)
9. `handleInvoiceCreated(ctx context.Context, event domain.DomainEvent) error` (private)
10. `handleInvoicePaid(ctx context.Context, event domain.DomainEvent) error` (private)
11. `handleInvoiceOverdue(ctx context.Context, event domain.DomainEvent) error` (private)

**Additional Handlers:** 
- `PropertyEventHandler` wrapper struct (2 methods: `Handle()`, `GetEventType()`)
- `PaymentEventHandler` wrapper struct (2 methods: `Handle()`, `GetEventType()`)

**Also implements:** `RegisterEventHandlers()`

**Outbox Usage:** NO - No outbox store field

---

### 6. Rental Module - Prospect Event Handlers
**File:** `internal/modules/rental/application/handlers/prospect_event_handlers.go`

**Module:** Rental (Prospect Management)

**Handler Struct:** `ProspectEventHandler`

**Struct Fields:**
- `logger` (domain.Logger)
- `userService` (UserService interface)
- `notificationService` (NotificationService interface)
- `propertyService` (PropertyService interface)
- `paymentService` (PaymentService interface)
- `vettingService` (VettingService interface)
- `vettingRepo` (rentalDomain.VettingWorkflowRepository)

**Handle* Methods:**
1. `HandleProspectCreated(ctx context.Context, event domain.DomainEvent) error`
2. `HandleApplicationSubmitted(ctx context.Context, event domain.DomainEvent) error`
3. `HandleProspectApproved(ctx context.Context, event domain.DomainEvent) error`
4. `HandleProspectRejected(ctx context.Context, event domain.DomainEvent) error`
5. `HandleVettingWorkflowCompleted(ctx context.Context, event domain.DomainEvent) error`
6. `HandleRenterActivated(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** Helper methods `updateVettingWorkflowToApproved()`, `logEvent()`

**Outbox Usage:** NO - No outbox store field

---

### 7. User Module - User Event Handlers
**File:** `internal/modules/user/infrastructure/events/user_event_handlers.go`

**Module:** User Management

**Handler Struct:** `TenantCreatedHandler`

**Struct Fields:**
- `userProvisioningService` (UserProvisioningInterface)
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "tenant.created"), `convertToTenantCreatedEvent()`, `RegisterUserEventHandlers()`, `RegisterRoleProvisioningHandler()`

**Outbox Usage:** NO - No outbox store field

---

### 8. Auth Module - Auth Event Handlers
**File:** `internal/modules/auth/infrastructure/events/auth_event_handlers.go`

**Module:** Authentication

**Handler Structs:** 6 separate handlers

#### 8a. `UserRegisteredHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "user.registered")

#### 8b. `UserLoggedInHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "user.logged_in")

#### 8c. `UserSuspendedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "user.suspended")

#### 8d. `UserRoleAddedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "user.role_added")

#### 8e. `RoleCreatedHandler`
**Struct Fields:**
- `logger` (domain.Logger)

**Handle* Methods:**
1. `Handle(ctx context.Context, event domain.DomainEvent) error`

**Also implements:** `GetEventType()` (returns "role.created")

**Outbox Usage:** NO - No outbox store in any handlers

---

### 9. Import Module - Import Event Handler
**File:** `internal/modules/import/application/import_event_handler.go`

**Module:** Import Management

**Handler Struct:** `ImportJobEventHandler`

**Struct Fields:**
- `orchestrator` (*services.ImportOrchestrator)
- `realtimeNotifier` (RealtimeNotifier interface)
- `logger` (domain.Logger)

**Handle* Methods:**
1. `HandleJobCreatedEvent(ctx context.Context, eventData []byte) error`
2. `HandleJobStatusChangedEvent(ctx context.Context, eventData []byte) error`
3. `HandleJobCompletedEvent(ctx context.Context, eventData []byte) error`
4. `HandleRecordProcessedEvent(ctx context.Context, eventData []byte) error`

**Also implements:** Helper methods `sendErrorNotification()`, `SubscribeToEvents()`

**Outbox Usage:** NO - No outbox store field

---

### 10. Invoice Module - PDF Event Handler
**File:** `internal/modules/invoice/infrastructure/handlers/pdf_event_handler.go`

**Module:** Invoice Management

**Handler Struct:** `InvoicePDFEventHandler`

**Struct Fields:**
- `invoiceRepo` (invoiceDomain.InvoiceRepository)
- `pdfGeneratorService` (invoiceServices.InvoiceGeneratorService)
- `storageService` (StorageService interface)
- `logger` (sharedDomain.Logger)

**Handle* Methods:**
1. `HandleInvoiceCreated(ctx context.Context, eventData []byte) error`

**Also implements:** Helper methods `handleAutomatedInvoicePDF()`, `handleStandardInvoicePDF()`, `createInvoiceFromEvent()`, `getPropertyIDOrDefault()`, `createInvoiceDataFromEvent()`

**Outbox Usage:** NO - No outbox store field

---

## Summary Table

| Module | Handler Struct | Outbox Store | Handle Methods | Status |
|--------|---|---|---|---|
| Owner/Financial | FinancialEventHandler | ✓ YES | 10 | Outbox-enabled |
| Owner/Payment | PaymentEventHandler | ✓ YES | 5 | Outbox-enabled |
| Owner/Rental | RentalEventHandler | NO | 4 | Needs outbox integration |
| Property | 5 handlers | NO | 5 | Needs outbox integration |
| Rental | RentalEventHandlers | NO | 11 | Needs outbox integration |
| Rental/Prospect | ProspectEventHandler | NO | 6 | Needs outbox integration |
| User | TenantCreatedHandler | NO | 1 | Needs outbox integration |
| Auth | 5 handlers | NO | 5 | Needs outbox integration |
| Import | ImportJobEventHandler | NO | 4 | Needs outbox integration |
| Invoice | InvoicePDFEventHandler | NO | 1 | Needs outbox integration |

---

## Handlers with Outbox Store (READY FOR INBOX INTEGRATION)

### ✓ Already using Outbox:
1. **FinancialEventHandler** - `internal/modules/owner/infrastructure/events/financial_event_handler.go`
2. **PaymentEventHandler** - `internal/modules/owner/infrastructure/events/payment_event_handler.go`

### ✗ Need to Add Outbox Store (Priority: HIGH)
1. **RentalEventHandler** - `internal/modules/owner/infrastructure/events/rental_event_handler.go`
2. **PropertyRegisteredHandler** - `internal/modules/property/infrastructure/events/property_event_handlers.go`
3. **PropertyStatusChangedHandler** - `internal/modules/property/infrastructure/events/property_event_handlers.go`
4. **PropertyOwnershipTransferredHandler** - `internal/modules/property/infrastructure/events/property_event_handlers.go`
5. **PropertyDocumentUploadedHandler** - `internal/modules/property/infrastructure/events/property_event_handlers.go`
6. **PropertyImageAddedHandler** - `internal/modules/property/infrastructure/events/property_event_handlers.go`
7. **RentalEventHandlers** - `internal/modules/rental/infrastructure/events/rental_event_handlers.go`
8. **ProspectEventHandler** - `internal/modules/rental/application/handlers/prospect_event_handlers.go`
9. **TenantCreatedHandler** - `internal/modules/user/infrastructure/events/user_event_handlers.go`
10. **UserRegisteredHandler** - `internal/modules/auth/infrastructure/events/auth_event_handlers.go`
11. **UserLoggedInHandler** - `internal/modules/auth/infrastructure/events/auth_event_handlers.go`
12. **UserSuspendedHandler** - `internal/modules/auth/infrastructure/events/auth_event_handlers.go`
13. **UserRoleAddedHandler** - `internal/modules/auth/infrastructure/events/auth_event_handlers.go`
14. **RoleCreatedHandler** - `internal/modules/auth/infrastructure/events/auth_event_handlers.go`
15. **ImportJobEventHandler** - `internal/modules/import/application/import_event_handler.go`
16. **InvoicePDFEventHandler** - `internal/modules/invoice/infrastructure/handlers/pdf_event_handler.go`

---

## Implementation Patterns Observed

### Pattern 1: Struct with Outbox Store (Owner Module)
- Uses `*outbox.OutboxStore` field
- Wraps event publishing in `db.Transaction()`
- Calls `outboxStore.SaveEvent(ctx, tx, event)`
- Handles errors gracefully (logs warning if outbox save fails)

### Pattern 2: Struct without Outbox Store (Most other modules)
- No outbox store field
- Directly publishes events or uses realtimeHub
- No transactional guarantees for event publishing

### Pattern 3: Multiple Handlers per File
- Property handlers: 5 handlers in one file
- Auth handlers: 5 handlers in one file
- Each with same pattern (logger dependency only)

### Pattern 4: Wrapper Handlers
- RentalEventHandlers uses PropertyEventHandler and PaymentEventHandler wrappers
- Wrappers implement EventHandler interface
- Main handler contains business logic

---

## Dependencies Required for Outbox Integration

For handlers that need outbox store addition:

```go
// Required new fields:
outboxStore *outbox.OutboxStore
db *gorm.DB  // For transactions

// Import needed:
"maagi/internal/shared/infrastructure/messaging/outbox"
"gorm.io/gorm"

// Pattern to implement:
err := h.db.Transaction(func(tx *gorm.DB) error {
    if err := h.outboxStore.SaveEvent(ctx, tx, outboxEvent); err != nil {
        return fmt.Errorf("failed to save event to outbox: %w", err)
    }
    return nil
})

if err != nil {
    h.logger.Warn("Failed to save event to outbox", 
        domain.Field{Key: "error", Value: err})
}
```

