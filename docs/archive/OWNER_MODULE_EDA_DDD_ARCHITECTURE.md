# Owner Module: Event-Driven Architecture (EDA) & Domain-Driven Design (DDD)

## Overview

The Owner module leverages Event-Driven Architecture (EDA) and Domain-Driven Design (DDD) to enable loose coupling and communication with other modules in the MAAGI property management system. This document explains how the Owner module interacts with other bounded contexts through domain events and shared abstractions.

## Architecture Patterns

### Domain-Driven Design Implementation

#### 1. Bounded Context
- **Owner Module** serves as a complete bounded context
- Encapsulates all owner-related business logic and data
- Maintains its own domain models, services, and repositories
- Exposes well-defined interfaces for external communication

#### 2. Domain Models & Aggregates
```go
// Owner as Aggregate Root
type Owner struct {
    sharedDomain.AggregateRoot  // Inherits event publishing capabilities
    ID       uuid.UUID
    OwnerType    OwnerType
    // ... other fields
}

// Financial Statement as Aggregate Root
type OwnerStatement struct {
    sharedDomain.AggregateRoot  // Event-driven capabilities
    ID              sharedDomain.ID
    OwnerID         uuid.UUID
    StatementType   OwnerStatementType
    // ... financial details
}
```

#### 3. Value Objects
- Shared domain value objects: `Money`, `Address`, `Email`, `Phone`, `ID`
- Owner-specific value objects: `TaxManagementPreference`, `CommissionType`
- Type safety and business rule encapsulation

### Event-Driven Architecture Implementation

#### 1. Domain Events
The Owner module publishes events through the `AggregateRoot` base class:

```go
// Owner publishes events when significant business events occur
func (o *Owner) UpdateStatus(status string, updatedBy uuid.UUID) {
    o.Status = status
    
    // Publish domain event
    event := OwnerStatusChangedEvent{
        OwnerID:   o.ID,
        NewStatus: status,
        Timestamp: time.Now().UTC(),
        UpdatedBy: updatedBy,
    }
    o.AddEvent(event)
}
```

#### 2. Financial Statement Events
```go
// Statement generation publishes events for other modules
func (s *OwnerStatement) UpdateStatus(newStatus OwnerStatementStatus, changedBy *uuid.UUID, reason string) {
    s.Status = newStatus
    
    // Publish statement status change event
    event := StatementStatusChangedEvent{
        StatementID: s.ID.UUID(),
        OwnerID:     s.OwnerID,
        OldStatus:   oldStatus,
        NewStatus:   newStatus,
        Timestamp:   time.Now().UTC(),
        ChangedBy:   changedBy,
        Reason:      reason,
    }
    s.AddEvent(event)
}
```

## Inter-Module Communication Patterns

### 1. Owner ↔ Property Module

#### Events Published by Owner Module:
- `OwnerRegisteredEvent`: When new owner is registered
- `OwnerStatusChangedEvent`: When owner status changes
- `OwnerBankAccountUpdatedEvent`: When payment details change

#### Events Consumed from Property Module:
- `PropertyOwnershipChangedEvent`: Updates ownership percentages
- `PropertySoldEvent`: Ends management relationship
- `RentCollectedEvent`: Triggers statement generation

```go
// Example: Owner responds to property events
type PropertyEventHandler struct {
    ownerService *services.OwnerService
}

func (h *PropertyEventHandler) HandleRentCollected(event PropertyRentCollectedEvent) error {
    // Update owner's rental income data
    return h.ownerService.RecordRentalIncome(
        event.OwnerID,
        event.PropertyID,
        event.Amount,
        event.Period,
    )
}
```

### 2. Owner ↔ Financial Module

#### Events Published by Owner Module:
- `StatementGeneratedEvent`: New financial statement created
- `PaymentDueEvent`: Payment scheduled for owner
- `PaymentProcessedEvent`: Payment completed

#### Integration with Financial Services:
```go
// Financial service integration through events
func (s *FinancialService) ProcessBiMonthlyPayments() {
    paymentBatch, err := s.GeneratePaymentBatch()
    if err != nil {
        return err
    }
    
    // Publish event for payment processing module
    event := PaymentBatchCreatedEvent{
        BatchID:     paymentBatch.ID,
        TotalAmount: paymentBatch.TotalAmount,
        OwnerCount:  len(paymentBatch.StatementIDs),
        Timestamp:   time.Now().UTC(),
    }
    
    // Event will be consumed by payment processing service
    s.eventBus.Publish(event)
}
```

### 3. Owner ↔ Tenant Module

#### Events Published by Owner Module:
- `OwnerPropertyAssignedEvent`: New property under management
- `PaymentScheduleUpdatedEvent`: Changes to payment preferences

#### Events Consumed from Tenant Module:
- `TenantRentPaidEvent`: Updates rental income calculations
- `TenantEvictedEvent`: Affects property availability

### 4. Owner ↔ Notification Module

#### Events Published by Owner Module:
- `StatementReadyEvent`: Statement needs to be sent
- `PaymentOverdueEvent`: Owner payment is late
- `DocumentExpiringEvent`: Owner documents need renewal

```go
// Event handler for notifications
func (s *OwnerStatement) MarkAsSent() {
    s.SentDate = &now
    
    // Publish event for notification tracking
    event := StatementSentEvent{
        StatementID:   s.ID.UUID(),
        OwnerID:       s.OwnerID,
        OwnerEmail:    s.OwnerEmail,
        StatementType: s.StatementType,
        AmountDue:     s.AmountDue,
        Timestamp:     time.Now().UTC(),
    }
    s.AddEvent(event)
}
```

## Event Bus Implementation

### 1. Event Publishing
```go
// Base aggregate root provides event publishing
type AggregateRoot struct {
    BaseEntity
    events []DomainEvent
    version int
}

func (a *AggregateRoot) AddEvent(event DomainEvent) {
    a.events = append(a.events, event)
    a.IncrementVersion()
}

func (a *AggregateRoot) GetEvents() []DomainEvent {
    return a.events
}

func (a *AggregateRoot) ClearEvents() {
    a.events = []DomainEvent{}
}
```

### 2. Event Processing
```go
// Repository pattern ensures events are published after persistence
func (r *PostgresOwnerRepository) Save(ctx context.Context, owner *domain.Owner) error {
    tx := r.db.Begin()
    defer tx.Rollback()
    
    // Save the aggregate
    if err := tx.Save(owner).Error; err != nil {
        return err
    }
    
    // Publish events after successful save
    for _, event := range owner.GetEvents() {
        if err := r.eventBus.Publish(ctx, event); err != nil {
            return err
        }
    }
    
    owner.ClearEvents()
    return tx.Commit().Error
}
```

## Benefits of EDA/DDD Approach

### 1. Loose Coupling
- Modules communicate through events, not direct dependencies
- Changes in one module don't require changes in others
- Easy to add new consumers of events

### 2. Scalability
- Event-driven communication enables horizontal scaling
- Modules can be deployed independently
- Async processing improves performance

### 3. Business Alignment
- Domain models reflect business concepts
- Events represent real business occurrences
- Easy to understand and maintain

### 4. Flexibility
- New business requirements can be handled by adding event handlers
- A/B testing and feature flags through event routing
- Easy integration with external systems

## Event Examples

### Owner Registration Flow
```
1. Owner registers → OwnerRegisteredEvent
2. Property module creates ownership records
3. Notification module sends welcome email
4. Financial module sets up payment schedule
5. Document module creates required document checklist
```

### Monthly Statement Generation Flow
```
1. Scheduler triggers statement generation
2. Financial service collects rental income data
3. StatementGeneratedEvent published
4. Notification service sends statement via email
5. Payment service schedules bi-monthly payment
6. StatementSentEvent confirms delivery
```

### Payment Processing Flow
```
1. Bi-monthly schedule triggers PaymentDueEvent
2. Payment service processes batch payments
3. PaymentProcessedEvent published per owner
4. Statement status updated to 'paid'
5. Accounting module records transactions
6. Notification service sends payment confirmations
```

## Monitoring & Observability

### Event Tracking
- All events include correlation IDs
- Event sourcing capabilities for audit trails
- Distributed tracing across module boundaries

### Health Checks
- Event processing lag monitoring
- Failed event retry mechanisms
- Dead letter queue for unprocessable events

## Future Enhancements

### 1. Event Sourcing
- Store all events for complete audit trail
- Replay events for debugging and recovery
- Temporal queries and projections

### 2. CQRS Integration
- Separate read/write models
- Optimized queries for different use cases
- Event-driven view updates

### 3. Saga Patterns
- Complex business processes spanning multiple modules
- Compensation actions for failed transactions
- Distributed transaction management

This architecture ensures the Owner module integrates seamlessly with other bounded contexts while maintaining clear boundaries and enabling independent evolution of business capabilities.