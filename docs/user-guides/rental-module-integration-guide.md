# Rental Module Integration Guide

## Overview

This document explains how the rental module integrates with the property and financial modules in the MAAGI real estate management system. The integration follows clean architecture principles with event-driven communication and adapter patterns.

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Property Module Integration](#property-module-integration)
3. [Financial Module Integration](#financial-module-integration)
4. [Event-Driven Communication](#event-driven-communication)
5. [Integration Workflows](#integration-workflows)
6. [API Integration Examples](#api-integration-examples)
7. [Error Handling](#error-handling)
8. [Security & Multi-tenancy](#security--multi-tenancy)

## Architecture Overview

### Integration Patterns

The rental module uses several architectural patterns for integration:

```
┌─────────────────────────────────────────────────────────────┐
│                    Rental Module                            │
├─────────────────────────────────────────────────────────────┤
│  Application Layer                                          │
│  ┌─────────────────┐  ┌─────────────────┐                  │
│  │ Lease Service   │  │ Payment Service │                  │
│  └─────────────────┘  └─────────────────┘                  │
│                                                             │
│  Integration Layer                                          │
│  ┌─────────────────┐  ┌─────────────────┐                  │
│  │ Property        │  │ Financial       │                  │
│  │ Adapter         │  │ Adapter         │                  │
│  └─────────────────┘  └─────────────────┘                  │
└─────────────────────────────────────────────────────────────┘
           │                          │
           ▼                          ▼
┌─────────────────┐          ┌─────────────────┐
│ Property Module │          │ Financial Module│
│                 │          │                 │
│ - Properties    │          │ - Payments      │
│ - Listings      │          │ - Invoices      │
│ - Maintenance   │          │ - Transactions  │
└─────────────────┘          └─────────────────┘
```

### Key Components

1. **Integration Interfaces** - Define contracts between modules
2. **Service Adapters** - Translate between module-specific APIs
3. **Event Handlers** - Process cross-module events
4. **Integration Service** - Orchestrates complex workflows
5. **Configuration** - Dependency injection and setup

## Property Module Integration

### Property Service Interface

The rental module interacts with properties through a well-defined interface:

```go
type PropertyServiceInterface interface {
    GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*PropertyInfo, error)
    ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status PropertyStatus, reason string, userID, tenantID domain.ID) error
    ValidatePropertyAvailability(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*PropertyAvailability, error)
    GetPropertyDetails(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*PropertyDetails, error)
    ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) ([]*PropertyInfo, int64, error)
}
```

### Property Integration Workflows

#### 1. Lease Creation Workflow

```mermaid
sequenceDiagram
    participant RS as Rental Service
    participant PA as Property Adapter
    participant PS as Property Service
    participant PDB as Property DB

    RS->>PA: ValidatePropertyAvailability(propertyID)
    PA->>PS: GetProperty(propertyID)
    PS->>PDB: Query property
    PDB-->>PS: Property data
    PS-->>PA: Property response
    PA->>PA: Check availability rules
    PA-->>RS: PropertyAvailability{IsAvailable: true}
    
    Note over RS: Create lease if property available
    
    RS->>PA: ChangePropertyStatus(propertyID, "rented")
    PA->>PS: ChangePropertyStatus(propertyID, "rented")
    PS->>PDB: Update property status
    PDB-->>PS: Success
    PS-->>PA: Success
    PA-->>RS: Success
```

#### 2. Property Status Synchronization

```go
// Property availability validation
availability, err := propertyService.ValidatePropertyAvailability(ctx, propertyID, tenantID)
if err != nil {
    return fmt.Errorf("failed to validate property availability: %w", err)
}

if !availability.IsAvailable {
    return fmt.Errorf("property is not available: %s", availability.ReasonUnavailable)
}

// Property status change during lease lifecycle
err := propertyService.ChangePropertyStatus(ctx, propertyID, "rented", "Property leased", userID, tenantID)
if err != nil {
    logger.Error("Failed to update property status", err)
}
```

#### 3. Property Data Retrieval

```go
// Get property details for lease creation
propertyInfo, err := propertyService.GetProperty(ctx, propertyID, userID, tenantID)
if err != nil {
    return fmt.Errorf("failed to get property: %w", err)
}

// Extract relevant information
monthlyRentEstimate := propertyInfo.MonthlyRentRange
propertyFeatures := propertyInfo.Features
propertyAddress := propertyInfo.Address
```

### Property Event Handling

The rental module responds to property events:

```go
// Property status changed event
func (s *RentalIntegrationService) HandlePropertyStatusChange(ctx context.Context, event PropertyStatusChangedEvent) error {
    switch event.NewStatus {
    case "sold":
        // Terminate active leases with proper notice
        leases, _ := s.leaseRepo.FindByProperty(ctx, event.PropertyID, event.TenantID)
        for _, lease := range leases {
            if lease.IsActive() {
                lease.Terminate(event.ChangedBy, "Property sold", time.Now().AddDate(0, 0, 30), 30)
                s.leaseRepo.Update(ctx, lease)
            }
        }
    case "under_repair":
        // Notify tenants of maintenance
        s.notifyTenantsOfMaintenance(ctx, event.PropertyID, event.Reason)
    }
    return nil
}

// Property ownership transfer event
func (s *RentalIntegrationService) HandlePropertyOwnershipTransfer(ctx context.Context, event PropertyOwnershipTransferredEvent) error {
    // Update landlord in active leases
    leases, _ := s.leaseRepo.FindByProperty(ctx, event.PropertyID, event.TenantID)
    for _, lease := range leases {
        if lease.IsActive() {
            lease.LandlordID = event.NewOwnerID
            s.leaseRepo.Update(ctx, lease)
            s.notifyTenantOfOwnershipChange(ctx, lease, event.NewOwnerID)
        }
    }
    return nil
}
```

## Financial Module Integration

### Financial Service Interfaces

The rental module integrates with financial services through multiple interfaces:

```go
// Payment Service Interface
type PaymentServiceInterface interface {
    InitiateRentPayment(ctx context.Context, request RentPaymentRequest, tenantID, userID domain.ID) (*PaymentResponse, error)
    ProcessSecurityDepositPayment(ctx context.Context, request SecurityDepositRequest, tenantID, userID domain.ID) (*PaymentResponse, error)
    GetPaymentStatus(ctx context.Context, paymentID, tenantID domain.ID) (*PaymentInfo, error)
    RefundSecurityDeposit(ctx context.Context, paymentID, tenantID, userID domain.ID, amount domain.Money, reason string) (*PaymentResponse, error)
    GetPaymentsByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*PaymentInfo, error)
    GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*PaymentInfo, error)
}

// Invoice Service Interface
type InvoiceServiceInterface interface {
    CreateRentInvoice(ctx context.Context, request RentInvoiceRequest, tenantID, createdBy domain.ID) (*InvoiceResponse, error)
    MarkInvoiceAsPaid(ctx context.Context, invoiceID, paymentID, tenantID domain.ID) error
    GetInvoicesByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*InvoiceInfo, error)
    GetOverdueInvoices(ctx context.Context, tenantID domain.ID) ([]*InvoiceInfo, error)
}
```

### Financial Integration Workflows

#### 1. Rent Payment Processing

```mermaid
sequenceDiagram
    participant T as Tenant
    participant RPS as Rent Payment Service
    participant FA as Financial Adapter
    participant FS as Financial Service
    participant PG as Payment Gateway

    T->>RPS: InitiateRentPayment(leaseID, amount)
    RPS->>RPS: Create RentPayment record
    RPS->>FA: InitiateRentPayment(request)
    FA->>FS: InitiatePayment(financialRequest)
    FS->>PG: ProcessPayment(paymentData)
    PG-->>FS: Payment response
    FS-->>FA: PaymentResponse
    FA-->>RPS: PaymentResponse with redirect URL
    RPS-->>T: Payment instructions & redirect
    
    Note over PG: Tenant completes payment
    
    PG->>FS: Webhook: Payment completed
    FS->>FS: Update payment status
    FS->>RPS: Publish PaymentCompletedEvent
    RPS->>RPS: Mark RentPayment as paid
```

#### 2. Invoice Generation and Payment

```go
// Automatic invoice creation for rent
func (s *RentalIntegrationService) createRentInvoice(ctx context.Context, lease *Lease, paymentDue *RentPayment) error {
    invoiceRequest := interfaces.RentInvoiceRequest{
        LeaseID:    lease.ID,
        TenantID:   lease.TenantUserID,
        PropertyID: lease.PropertyID,
        Amount:     paymentDue.AmountDue,
        DueDate:    paymentDue.DueDate,
        Description: fmt.Sprintf("Rent for %s - %s", 
            paymentDue.DueDate.Format("January 2006"), lease.PropertyID),
        LineItems: []InvoiceLineItem{
            {
                Description: "Monthly Rent",
                Quantity:    1,
                UnitPrice:   lease.MonthlyRent,
                TotalPrice:  lease.MonthlyRent,
                ItemType:    "rent",
            },
        },
        BillingInfo: s.getBillingInfo(ctx, lease),
    }

    response, err := s.invoiceService.CreateRentInvoice(ctx, invoiceRequest, lease.TenantID, lease.UpdatedBy)
    if err != nil {
        return fmt.Errorf("failed to create rent invoice: %w", err)
    }

    // Link invoice to rent payment
    paymentDue.InvoiceID = &response.InvoiceID
    return s.paymentRepo.Update(ctx, paymentDue)
}
```

#### 3. Security Deposit Handling

```go
// Security deposit payment during lease creation
func (s *LeaseServiceWithIntegration) processSecurityDeposit(ctx context.Context, lease *Lease) error {
    if lease.SecurityDeposit.Amount > 0 {
        depositRequest := interfaces.SecurityDepositRequest{
            LeaseID:       lease.ID,
            Amount:        lease.SecurityDeposit,
            PaymentMethod: financialDomain.PaymentMethodBankTransfer,
            Provider:      "default",
            Description:   fmt.Sprintf("Security deposit for lease %s", lease.ID),
            PayerInfo:     s.getTenantPayerInfo(ctx, lease.TenantUserID),
        }

        response, err := s.PaymentService.ProcessSecurityDepositPayment(ctx, depositRequest, lease.TenantID, lease.CreatedBy)
        if err != nil {
            return fmt.Errorf("failed to process security deposit: %w", err)
        }

        // Store deposit payment reference
        lease.RentalConditions.Metadata["security_deposit_payment_id"] = response.PaymentID
        return s.leaseRepo.Update(ctx, lease)
    }
    return nil
}

// Security deposit refund during lease termination
func (s *RentalIntegrationService) processSecurityDepositRefund(ctx context.Context, lease *Lease) error {
    if depositPaymentID, exists := lease.RentalConditions.Metadata["security_deposit_payment_id"]; exists {
        paymentID, _ := domain.ParseID(depositPaymentID.(string))
        
        // Calculate refund amount (may be less than deposit due to damages)
        refundAmount := s.calculateDepositRefund(ctx, lease)
        
        if refundAmount.Amount > 0 {
            _, err := s.paymentService.RefundSecurityDeposit(ctx, paymentID, lease.TenantID, lease.UpdatedBy, refundAmount, "Lease termination refund")
            return err
        }
    }
    return nil
}
```

### Financial Event Handling

```go
// Payment completed event handling
func (s *RentalIntegrationService) HandlePaymentCompleted(ctx context.Context, event PaymentCompletedEvent) error {
    if event.LeaseID != nil {
        // Find corresponding rent payment
        payments, err := s.paymentRepo.FindByLease(ctx, *event.LeaseID, event.TenantID)
        if err != nil {
            return err
        }

        for _, payment := range payments {
            if payment.AmountDue.Amount == event.Amount.Amount && payment.Status == PaymentStatusPending {
                // Mark as paid
                err := payment.MarkAsPaid(event.Amount, event.PaymentID.String(), event.CompletedAt)
                if err != nil {
                    return err
                }

                err = s.paymentRepo.Update(ctx, payment)
                if err != nil {
                    return err
                }

                // Mark invoice as paid if exists
                if event.InvoiceID != nil {
                    err = s.invoiceService.MarkInvoiceAsPaid(ctx, *event.InvoiceID, event.PaymentID, event.TenantID)
                    if err != nil {
                        s.logger.Error("Failed to mark invoice as paid", err)
                    }
                }
                break
            }
        }
    }
    return nil
}

// Payment failed event handling
func (s *RentalIntegrationService) HandlePaymentFailed(ctx context.Context, event PaymentFailedEvent) error {
    if event.LeaseID != nil {
        lease, err := s.leaseRepo.GetByIDWithTenant(ctx, *event.LeaseID, event.TenantID)
        if err != nil {
            return err
        }

        // Apply late fees if payment is overdue
        payments, err := s.paymentRepo.FindByLease(ctx, *event.LeaseID, event.TenantID)
        if err != nil {
            return err
        }

        for _, payment := range payments {
            if payment.AmountDue.Amount == event.Amount.Amount && time.Now().After(payment.DueDate) {
                lateFee := lease.CalculateLateFee(payment.AmountDue)
                if lateFee.Amount > 0 {
                    payment.LateFee = &lateFee
                    payment.TotalDue = domain.Money{
                        Amount:   payment.AmountDue.Amount + lateFee.Amount,
                        Currency: payment.AmountDue.Currency,
                    }
                    s.paymentRepo.Update(ctx, payment)
                }
                break
            }
        }
    }
    return nil
}
```

## Event-Driven Communication

### Event Flow Architecture

```mermaid
graph TD
    A[Rental Module] -->|Publishes| B[Event Bus]
    C[Property Module] -->|Publishes| B
    D[Financial Module] -->|Publishes| B
    
    B -->|Delivers| E[Property Event Handler]
    B -->|Delivers| F[Payment Event Handler] 
    B -->|Delivers| G[Invoice Event Handler]
    
    E --> H[Update Lease Status]
    F --> I[Update Payment Records]
    G --> J[Update Invoice Status]
    
    H --> K[Notify Tenants]
    I --> L[Apply Late Fees]
    J --> M[Generate Reports]
```

### Event Types

#### Outbound Events (Published by Rental Module)

```go
// Lease lifecycle events
type LeaseActivatedEvent struct {
    LeaseID      domain.ID    `json:"lease_id"`
    PropertyID   domain.ID    `json:"property_id"`
    TenantUserID domain.ID    `json:"tenant_user_id"`
    MonthlyRent  domain.Money `json:"monthly_rent"`
    StartDate    time.Time    `json:"start_date"`
    EndDate      time.Time    `json:"end_date"`
}

type LeaseTerminatedEvent struct {
    LeaseID           domain.ID `json:"lease_id"`
    PropertyID        domain.ID `json:"property_id"`
    TerminationReason string    `json:"termination_reason"`
    TerminationDate   time.Time `json:"termination_date"`
}

type LeaseRenewedEvent struct {
    OldLeaseID domain.ID `json:"old_lease_id"`
    NewLeaseID domain.ID `json:"new_lease_id"`
    PropertyID domain.ID `json:"property_id"`
    NewEndDate time.Time `json:"new_end_date"`
}
```

#### Inbound Events (Consumed by Rental Module)

```go
// Property events
type PropertyStatusChangedEvent struct {
    PropertyID domain.ID                     `json:"property_id"`
    OldStatus  propertyDomain.PropertyStatus `json:"old_status"`
    NewStatus  propertyDomain.PropertyStatus `json:"new_status"`
    Reason     string                        `json:"reason"`
}

// Financial events
type PaymentCompletedEvent struct {
    PaymentID   domain.ID                   `json:"payment_id"`
    Amount      domain.Money                `json:"amount"`
    PaymentType financialDomain.PaymentType `json:"payment_type"`
    LeaseID     *domain.ID                  `json:"lease_id,omitempty"`
    InvoiceID   *domain.ID                  `json:"invoice_id,omitempty"`
}
```

### Event Registration

```go
// Register event handlers during application startup
func (h *RentalEventHandlers) RegisterEventHandlers(eventBus domain.EventBus) error {
    // Property events
    eventBus.Subscribe("property.status_changed", h.HandlePropertyEvent)
    eventBus.Subscribe("property.ownership_transferred", h.HandlePropertyEvent)
    
    // Financial events
    eventBus.Subscribe("payment.completed", h.HandlePaymentEvent)
    eventBus.Subscribe("payment.failed", h.HandlePaymentEvent)
    eventBus.Subscribe("payment.refunded", h.HandlePaymentEvent)
    
    // Invoice events
    eventBus.Subscribe("invoice.created", h.HandleInvoiceEvent)
    eventBus.Subscribe("invoice.paid", h.HandleInvoiceEvent)
    eventBus.Subscribe("invoice.overdue", h.HandleInvoiceEvent)
    
    return nil
}
```

## Integration Workflows

### Complete Lease Lifecycle Workflow

```mermaid
sequenceDiagram
    participant T as Tenant
    participant RS as Rental Service
    participant PS as Property Service
    participant FS as Financial Service
    participant EB as Event Bus

    Note over T,EB: 1. Lease Creation
    T->>RS: CreateLease(propertyID, terms)
    RS->>PS: ValidatePropertyAvailability(propertyID)
    PS-->>RS: Available
    RS->>RS: Create lease record
    RS->>PS: ChangePropertyStatus(propertyID, "rented")
    RS->>FS: ProcessSecurityDeposit(depositAmount)
    FS-->>RS: Deposit payment initiated
    RS->>EB: Publish LeaseCreatedEvent
    RS-->>T: Lease created successfully

    Note over T,EB: 2. Lease Activation
    RS->>RS: ActivateLease(leaseID)
    RS->>RS: Generate payment schedule
    RS->>FS: CreateRentInvoices(paymentSchedule)
    RS->>EB: Publish LeaseActivatedEvent
    EB->>PS: Update property status
    EB->>FS: Set up recurring billing

    Note over T,EB: 3. Monthly Rent Payment
    T->>FS: InitiatePayment(rentAmount)
    FS->>FS: Process payment
    FS->>EB: Publish PaymentCompletedEvent
    EB->>RS: Update rent payment record
    RS->>FS: Mark invoice as paid

    Note over T,EB: 4. Lease Termination
    RS->>RS: TerminateLease(leaseID, reason)
    RS->>FS: RefundSecurityDeposit(calculations)
    RS->>PS: ChangePropertyStatus(propertyID, "available")
    RS->>EB: Publish LeaseTerminatedEvent
    EB->>FS: Stop recurring billing
```

### Payment Processing Workflow

```mermaid
flowchart TD
    A[Rent Payment Due] --> B{Payment Initiated?}
    B -->|No| C[Send Payment Reminder]
    B -->|Yes| D[Process Payment]
    
    D --> E{Payment Successful?}
    E -->|Yes| F[Mark Payment as Paid]
    E -->|No| G[Handle Payment Failure]
    
    F --> H[Update Invoice Status]
    F --> I[Generate Receipt]
    F --> J[Update Lease Record]
    
    G --> K{Grace Period?}
    K -->|Yes| L[Schedule Retry]
    K -->|No| M[Apply Late Fee]
    
    M --> N[Send Overdue Notice]
    N --> O{Still Unpaid?}
    O -->|Yes| P[Escalate to Collections]
    O -->|No| Q[Resume Normal Flow]
    
    L --> B
    C --> B
```

## API Integration Examples

### 1. Creating a Lease with Full Integration

```go
// Enhanced lease creation with property and financial integration
func (api *LeaseHandler) CreateLeaseWithIntegration(c *gin.Context) {
    var req CreateLeaseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // Get user context
    tenantID := auth.GetTenantID(c)
    userID := auth.GetUserID(c)

    // Use integration service
    leaseService := api.integrationConfig.GetLeaseServiceWithIntegration()
    
    // Create lease with property validation and financial setup
    response, err := leaseService.CreateLeaseWithIntegration(c.Request.Context(), req, tenantID, userID)
    if err != nil {
        if errors.Is(err, ErrPropertyNotAvailable) {
            c.JSON(409, gin.H{"error": "Property is not available for lease"})
            return
        }
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(201, response)
}
```

### 2. Processing Rent Payment

```go
// Rent payment with financial service integration
func (api *PaymentHandler) InitiateRentPayment(c *gin.Context) {
    var req InitiateRentPaymentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    tenantID := auth.GetTenantID(c)
    userID := auth.GetUserID(c)

    // Use integration service
    paymentService := api.integrationConfig.GetPaymentServiceWithIntegration()
    
    // Create rental payment and initiate financial payment
    response, err := paymentService.InitiateRentPaymentWithIntegration(c.Request.Context(), req, tenantID, userID)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    // Return payment details with redirect URL for external payment
    c.JSON(200, gin.H{
        "payment_id":     response.Payment.ID,
        "redirect_url":   response.PaymentURL,
        "instructions":   response.PaymentInstructions,
        "due_date":       response.Payment.DueDate,
        "amount":         response.Payment.AmountDue,
    })
}
```

### 3. Handling Property Status Change

```go
// Webhook endpoint for property status changes
func (api *PropertyWebhookHandler) HandlePropertyStatusChange(c *gin.Context) {
    var event PropertyStatusChangedEvent
    if err := c.ShouldBindJSON(&event); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // Validate webhook signature
    if !api.validateWebhookSignature(c.GetHeader("X-Signature"), event) {
        c.JSON(401, gin.H{"error": "Invalid signature"})
        return
    }

    // Handle the event
    err := api.integrationService.HandlePropertyStatusChange(c.Request.Context(), event)
    if err != nil {
        api.logger.Error("Failed to handle property status change", err)
        c.JSON(500, gin.H{"error": "Failed to process event"})
        return
    }

    c.JSON(200, gin.H{"status": "processed"})
}
```

## Error Handling

### Cross-Module Error Scenarios

#### 1. Property Integration Errors

```go
// Property validation failure
type PropertyValidationError struct {
    PropertyID domain.ID
    Reason     string
}

func (e PropertyValidationError) Error() string {
    return fmt.Sprintf("property %s validation failed: %s", e.PropertyID, e.Reason)
}

// Handle property unavailable during lease creation
func (s *LeaseServiceWithIntegration) handlePropertyUnavailable(ctx context.Context, propertyID domain.ID) error {
    // Check if property became unavailable due to recent lease
    availability, err := s.PropertyService.ValidatePropertyAvailability(ctx, propertyID, s.tenantID)
    if err != nil {
        return fmt.Errorf("failed to revalidate property: %w", err)
    }

    if !availability.IsAvailable {
        return PropertyValidationError{
            PropertyID: propertyID,
            Reason:     availability.ReasonUnavailable,
        }
    }

    return nil
}
```

#### 2. Financial Integration Errors

```go
// Payment processing errors
type PaymentProcessingError struct {
    PaymentID domain.ID
    Provider  string
    Code      string
    Message   string
}

func (e PaymentProcessingError) Error() string {
    return fmt.Sprintf("payment %s failed with %s: %s (%s)", e.PaymentID, e.Provider, e.Message, e.Code)
}

// Handle payment failure with retry logic
func (s *PaymentServiceWithIntegration) handlePaymentFailure(ctx context.Context, payment *RentPayment, err error) error {
    // Parse the error
    var paymentError PaymentProcessingError
    if errors.As(err, &paymentError) {
        switch paymentError.Code {
        case "insufficient_funds":
            // Schedule retry after grace period
            return s.schedulePaymentRetry(ctx, payment, time.Hour*24)
        case "card_declined":
            // Notify tenant to update payment method
            return s.notifyPaymentMethodUpdate(ctx, payment)
        case "temporary_error":
            // Retry immediately
            return s.retryPayment(ctx, payment)
        default:
            // Mark as failed and apply late fees
            return s.handleDefinitiveFailure(ctx, payment, paymentError.Message)
        }
    }

    return err
}
```

#### 3. Event Processing Errors

```go
// Event handling with circuit breaker pattern
type EventProcessor struct {
    circuitBreaker *CircuitBreaker
    logger         domain.Logger
}

func (p *EventProcessor) ProcessEvent(ctx context.Context, event domain.DomainEvent) error {
    return p.circuitBreaker.Execute(func() error {
        switch event.GetEventType() {
        case "payment.completed":
            return p.handlePaymentCompleted(ctx, event)
        case "property.status_changed":
            return p.handlePropertyStatusChanged(ctx, event)
        default:
            p.logger.Warn("Unknown event type", domain.Field{Key: "type", Value: event.GetEventType()})
            return nil
        }
    })
}

// Retry failed event processing
func (p *EventProcessor) retryFailedEvents(ctx context.Context) {
    failedEvents := p.getFailedEvents(ctx)
    for _, event := range failedEvents {
        if err := p.ProcessEvent(ctx, event); err != nil {
            p.logger.Error("Event retry failed", 
                domain.Field{Key: "event_id", Value: event.GetEventID()},
                domain.Field{Key: "error", Value: err.Error()},
            )
        }
    }
}
```

### Error Recovery Strategies

1. **Compensation Actions** - Reverse operations when integration fails
2. **Retry Mechanisms** - Automatic retry with exponential backoff
3. **Circuit Breakers** - Prevent cascading failures
4. **Event Replay** - Reprocess failed events
5. **Manual Intervention** - Alert administrators for critical failures

## Security & Multi-tenancy

### Tenant Isolation

All integration operations enforce strict tenant isolation:

```go
// Tenant validation in adapter methods
func (a *PropertyServiceAdapter) GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*PropertyInfo, error) {
    // Validate tenant access
    if !a.validateTenantAccess(ctx, propertyID, tenantID) {
        return nil, domain.ErrUnauthorizedAccess
    }

    response, err := a.propertyService.GetProperty(ctx, propertyID, userID, tenantID)
    if err != nil {
        return nil, err
    }

    // Ensure response belongs to correct tenant
    if response.Property.TenantID != tenantID {
        return nil, domain.ErrUnauthorizedAccess
    }

    return a.convertToPropertyInfo(response.Property), nil
}
```

### Authentication & Authorization

```go
// API security middleware
func (api *IntegrationAPI) requireTenantContext() gin.HandlerFunc {
    return func(c *gin.Context) {
        tenantID := auth.GetTenantID(c)
        if tenantID.IsEmpty() {
            c.JSON(401, gin.H{"error": "Tenant context required"})
            c.Abort()
            return
        }

        userID := auth.GetUserID(c)
        if userID.IsEmpty() {
            c.JSON(401, gin.H{"error": "User authentication required"})
            c.Abort()
            return
        }

        // Validate user has access to tenant
        if !api.authService.ValidateUserTenantAccess(c.Request.Context(), userID, tenantID) {
            c.JSON(403, gin.H{"error": "Access denied to tenant resources"})
            c.Abort()
            return
        }

        c.Next()
    }
}
```

### Data Privacy

```go
// PII handling in cross-module communication
func (a *FinancialServiceAdapter) sanitizePaymentData(payment *PaymentInfo) *PaymentInfo {
    // Remove sensitive data when crossing module boundaries
    sanitized := *payment
    
    // Keep only necessary fields for rental module
    sanitized.PayerEmail = maskEmail(payment.PayerEmail)
    sanitized.PayerPhone = maskPhone(payment.PayerPhone)
    
    // Remove detailed financial data
    sanitized.ProviderDetails = nil
    
    return &sanitized
}

func maskEmail(email string) string {
    parts := strings.Split(email, "@")
    if len(parts) != 2 {
        return "***@***.***"
    }
    
    username := parts[0]
    domain := parts[1]
    
    if len(username) <= 2 {
        return "***@" + domain
    }
    
    return username[:2] + "***@" + domain
}
```

## Conclusion

The rental module integration provides a robust, secure, and scalable foundation for cross-module communication. Key benefits include:

1. **Loose Coupling** - Modules remain independent with clear interfaces
2. **Event-Driven Architecture** - Asynchronous communication prevents blocking
3. **Error Resilience** - Comprehensive error handling and recovery
4. **Multi-tenant Security** - Strict tenant isolation at all levels
5. **Extensibility** - Easy to add new integrations and features

This architecture ensures that the rental module can effectively coordinate with property and financial modules while maintaining system reliability and performance.