# 📊 Backend API Extension & EDA Integration Proposal

**Date**: August 31, 2025  
**Document**: 102-BACKEND_API_EDA_PROPOSAL.md  
**Status**: Analysis & Recommendation  

## 🎯 Executive Summary

The MAAGI platform currently implements a robust Event-Driven Architecture (EDA) using NATS as the message broker. The existing financial functionality requires extension to support owner payment management workflows. This proposal outlines how to leverage the existing EDA infrastructure while adding the required REST APIs.

## 🏗️ Current Architecture Analysis

### ✅ **Existing EDA Infrastructure**

1. **NATS Message Broker**
   - Configured via environment variable: `NATS_URL=nats://localhost:4222`
   - Managed through `EventSystem` in `/internal/shared/infrastructure/events/`
   - Supports publish/subscribe and request/reply patterns

2. **Event Bus Implementation**
   ```go
   // Core components already in place:
   - EventSystem: Central event management
   - EventBus: Domain event interface
   - NATSEventBus: NATS-specific implementation
   - EventPublisherService: Publishing domain events
   - EventAwareUnitOfWork: Transactional event publishing
   ```

3. **Domain Events Pattern**
   - Base event structure: `BaseDomainEvent`
   - Module-specific events (e.g., `OwnerCreatedEvent`, `PaymentReceivedEvent`)
   - Event handlers for cross-module communication

### 📍 **Current Event Flow Example**

```mermaid
graph LR
    A[Rental Payment Received] -->|PublishEvent| B[NATS]
    B -->|Subscribe| C[RentalEventHandler]
    C -->|Update| D[Owner Financial Records]
    C -->|Check| E[Statement Generation]
    E -->|Publish| F[StatementGeneratedEvent]
```

## 🚀 Proposed Backend Extensions

### **Phase 1: Event-Driven Payment Processing**

#### 1.1 New Domain Events

```go
// Owner Payment Events
const (
    PaymentBatchCreatedEventType     = "owner.payment.batch_created"
    PaymentBatchProcessedEventType   = "owner.payment.batch_processed"
    TransferOrderCreatedEventType    = "owner.payment.transfer_created"
    TransferOrderApprovedEventType   = "owner.payment.transfer_approved"
    CommissionCalculatedEventType    = "owner.payment.commission_calculated"
    StatementGeneratedEventType      = "owner.payment.statement_generated"
)

type PaymentBatchCreatedEvent struct {
    domain.BaseDomainEvent
    BatchID      domain.ID    `json:"batch_id"`
    ScheduleType string       `json:"schedule_type"`
    TotalAmount  Money        `json:"total_amount"`
    OwnerCount   int          `json:"owner_count"`
}

type CommissionCalculatedEvent struct {
    domain.BaseDomainEvent
    PropertyID      domain.ID `json:"property_id"`
    OwnerID         domain.ID `json:"owner_id"`
    RentAmount      Money     `json:"rent_amount"`
    CommissionAmount Money    `json:"commission_amount"`
    CommissionRate  float64   `json:"commission_rate"`
}
```

#### 1.2 Event Handlers

```go
// PaymentBatchEventHandler processes payment batch events
type PaymentBatchEventHandler struct {
    paymentService   *PaymentService
    transferService  *TransferService
    notificationBus  domain.EventBus
}

func (h *PaymentBatchEventHandler) HandleBatchCreated(ctx context.Context, event PaymentBatchCreatedEvent) error {
    // 1. Validate batch
    // 2. Calculate individual payments
    // 3. Publish individual payment events
    // 4. Update batch status
    return nil
}
```

### **Phase 2: REST API with Event Publishing**

#### 2.1 Payment Batch API

```go
// POST /api/v1/owner-payments/batches
func (h *PaymentBatchHandler) CreateBatch(c *gin.Context) {
    // 1. Validate request
    batch, err := h.service.CreatePaymentBatch(ctx, request)
    
    // 2. Publish event
    event := NewPaymentBatchCreatedEvent(batch)
    h.eventSystem.PublishEvent(ctx, event)
    
    // 3. Return response
    c.JSON(http.StatusCreated, batch)
}
```

#### 2.2 Async Processing Pattern

```go
// Batch processing happens asynchronously via events
func (s *PaymentBatchService) ProcessBatchAsync(ctx context.Context, batchID string) {
    // Publish processing request
    event := NewBatchProcessingRequestedEvent(batchID)
    s.eventBus.Publish(ctx, "payment.batch.process", event)
    
    // Handler processes in background
    // Updates sent via WebSocket/SSE
}
```

### **Phase 3: Real-time Updates Integration**

#### 3.1 WebSocket Events

```go
// Existing WebSocket hub can broadcast payment updates
type PaymentUpdateMessage struct {
    Type    string      `json:"type"`
    BatchID string      `json:"batch_id"`
    Status  string      `json:"status"`
    Data    interface{} `json:"data"`
}

// In event handler
func (h *PaymentEventHandler) HandleBatchProcessed(ctx context.Context, event PaymentBatchProcessedEvent) error {
    // Broadcast to WebSocket clients
    msg := PaymentUpdateMessage{
        Type:    "BATCH_PROCESSED",
        BatchID: event.BatchID.String(),
        Status:  "COMPLETED",
        Data:    event.Summary,
    }
    h.realtimeHub.Broadcast("payment_updates", msg)
    return nil
}
```

## 🔄 Implementation Strategy

### **Option 1: Event-First Architecture (Recommended)**

**Advantages:**
- Leverages existing NATS infrastructure
- Asynchronous processing for better scalability
- Natural audit trail through events
- Decoupled modules

**Implementation:**
1. Create domain events for all payment operations
2. Implement event handlers for business logic
3. REST APIs become thin layers that publish events
4. Use event sourcing for payment batch state

```go
// Example: Event-sourced payment batch
type PaymentBatch struct {
    domain.BaseAggregate
    ID           domain.ID
    Status       string
    Events       []domain.DomainEvent
}

func (b *PaymentBatch) Process() error {
    // Apply business rules
    // Record event
    b.AddDomainEvent(NewPaymentBatchProcessedEvent(b.ID))
    return nil
}
```

### **Option 2: Hybrid Approach**

**For immediate needs:**
1. Implement REST APIs with direct database operations
2. Publish events after successful operations
3. Gradually migrate to event-first as system matures

```go
func (s *PaymentService) CreateBatch(ctx context.Context, req CreateBatchRequest) (*PaymentBatch, error) {
    // Traditional service logic
    batch, err := s.repo.CreateBatch(ctx, req)
    
    // Publish event for other modules
    if err == nil {
        event := NewPaymentBatchCreatedEvent(batch)
        s.eventBus.PublishAsync(ctx, event)
    }
    
    return batch, err
}
```

## 📊 Specific API Implementations

### 1. **Dashboard Metrics API**

```go
// Aggregate data from multiple event streams
func (s *DashboardService) GetMetrics(ctx context.Context, period Period) (*DashboardMetrics, error) {
    // Subscribe to multiple event streams
    paymentEvents := s.eventBus.Subscribe("owner.payment.*")
    rentalEvents := s.eventBus.Subscribe("rental.payment.*")
    
    // Aggregate in real-time
    metrics := s.aggregateMetrics(paymentEvents, rentalEvents, period)
    
    return metrics, nil
}
```

### 2. **Commission Calculation Service**

```go
// Commission calculation publishes events for transparency
func (s *CommissionService) CalculateCommission(ctx context.Context, req CommissionRequest) (*Commission, error) {
    commission := s.calculator.Calculate(req)
    
    // Publish for audit and reporting
    event := NewCommissionCalculatedEvent(commission)
    s.eventBus.Publish(ctx, "commission.calculated", event)
    
    return commission, nil
}
```

### 3. **Transfer Order Management**

```go
// Transfer orders use saga pattern for multi-step processing
type TransferOrderSaga struct {
    transferService *TransferService
    bankService     *BankService
    eventBus        domain.EventBus
}

func (s *TransferOrderSaga) Execute(ctx context.Context, order TransferOrder) error {
    // Step 1: Validate
    s.eventBus.Publish(ctx, "transfer.validating", order)
    
    // Step 2: Bank verification
    s.eventBus.Publish(ctx, "transfer.verifying", order)
    
    // Step 3: Execute transfer
    s.eventBus.Publish(ctx, "transfer.executing", order)
    
    // Step 4: Confirmation
    s.eventBus.Publish(ctx, "transfer.completed", order)
    
    return nil
}
```

## 🎯 Benefits of EDA Integration

1. **Scalability**: Async processing handles high loads
2. **Resilience**: Event replay for failure recovery
3. **Auditability**: Complete event history
4. **Flexibility**: Easy to add new consumers
5. **Real-time**: WebSocket integration for live updates

## 📋 Implementation Roadmap

### **Week 1: Foundation**
- [ ] Define all payment domain events
- [ ] Create event handlers for existing operations
- [ ] Set up event store for payment batches

### **Week 2: Core APIs**
- [ ] Implement batch creation with events
- [ ] Add commission calculation service
- [ ] Create dashboard aggregation service

### **Week 3: Advanced Features**
- [ ] Transfer order saga implementation
- [ ] WebSocket real-time updates
- [ ] Event replay mechanisms

### **Week 4: Testing & Optimization**
- [ ] Integration tests with NATS
- [ ] Performance testing
- [ ] Event versioning strategy

## 🔧 Technical Requirements

### Infrastructure:
- NATS cluster for production
- Event store (PostgreSQL with JSONB)
- Redis for caching aggregated metrics

### Monitoring:
- NATS monitoring dashboard
- Event flow visualization
- Latency metrics for event processing

## 📈 Success Metrics

- Event processing latency < 100ms
- Payment batch processing < 5 seconds for 100 owners
- Zero message loss with at-least-once delivery
- 99.9% uptime for event system

## 🚀 Next Steps

1. **Approval**: Review and approve EDA-first approach
2. **Event Schema**: Define complete event schema
3. **POC**: Implement payment batch with events
4. **Migration Plan**: Strategy for existing payment data

---

**Recommendation**: Adopt Event-First Architecture leveraging existing NATS infrastructure for maximum scalability and maintainability.