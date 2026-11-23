# Property Events Guide

**Module**: Property Management
**Stream**: `property-events`
**Event Count**: 7 events
**Last Updated**: 2025-11-08

---

## Overview

Property events track the complete lifecycle of real estate properties in the MAAGI system, from initial registration through ownership transfers and eventual deletion. These events form the foundation for property-centric workflows across listing, rental, and financial modules.

### Key Responsibilities

- Property lifecycle management (CRUD operations)
- Ownership tracking and transfers
- Status transitions (active, inactive, sold, etc.)
- Media asset management (photos, documents)
- Integration with listings, rentals, and financial records

---

## Event Types

### 1. property.registered

**Description**: Fired when a new property is added to the system

**Payload Structure**:
```go
type PropertyRegisteredEvent struct {
    PropertyID   domain.ID
    TenantID     domain.ID
    UserID       domain.ID
    OwnerID      domain.ID
    Address      Address
    PropertyType string // "residential", "commercial", "industrial"
    Status       string // "active", "inactive"
    Metadata     map[string]interface{}
    OccurredAt   time.Time
}

type Address struct {
    Street     string
    City       string
    State      string
    PostalCode string
    Country    string
}
```

**Usage Example**:
```go
event := &PropertyRegisteredEvent{
    PropertyID:   propertyID,
    TenantID:     tenantID,
    UserID:       userID,
    OwnerID:      ownerID,
    Address:      address,
    PropertyType: "residential",
    Status:       "active",
    OccurredAt:   time.Now(),
}

err := eventBus.Publish(ctx, event)
```

**Triggered By**:
- Property registration API endpoint
- Bulk property import operations
- Migration scripts

**Consumed By**:
- Listing service (create default listing)
- Search indexer (add to search index)
- Notification service (notify owner)
- Analytics service (update KPIs)

---

### 2. property.updated

**Description**: Fired when property details are modified

**Payload Structure**:
```go
type PropertyUpdatedEvent struct {
    PropertyID    domain.ID
    TenantID      domain.ID
    UserID        domain.ID
    Changes       map[string]interface{} // field → new value
    PreviousState map[string]interface{} // field → old value
    OccurredAt    time.Time
}
```

**Usage Example**:
```go
event := &PropertyUpdatedEvent{
    PropertyID: propertyID,
    TenantID:   tenantID,
    UserID:     userID,
    Changes: map[string]interface{}{
        "square_feet": 2500,
        "bedrooms":    4,
    },
    PreviousState: map[string]interface{}{
        "square_feet": 2000,
        "bedrooms":    3,
    },
    OccurredAt: time.Now(),
}
```

**Consumed By**:
- Search indexer (update index)
- Listing service (update listings)
- Audit log service (track changes)

---

### 3. property.deleted

**Description**: Fired when a property is removed from the system

**Payload Structure**:
```go
type PropertyDeletedEvent struct {
    PropertyID domain.ID
    TenantID   domain.ID
    UserID     domain.ID
    Reason     string
    OccurredAt time.Time
}
```

**Consumed By**:
- Listing service (deactivate listings)
- Search indexer (remove from index)
- Rental service (terminate active leases)
- Financial service (close accounts)

---

### 4. property.ownership_transferred

**Description**: Fired when property ownership changes

**Payload Structure**:
```go
type PropertyOwnershipTransferredEvent struct {
    PropertyID    domain.ID
    TenantID      domain.ID
    UserID        domain.ID
    PreviousOwner domain.ID
    NewOwner      domain.ID
    TransferDate  time.Time
    Reason        string
    OccurredAt    time.Time
}
```

**Usage Example**:
```go
event := &PropertyOwnershipTransferredEvent{
    PropertyID:    propertyID,
    TenantID:      tenantID,
    UserID:        userID,
    PreviousOwner: oldOwnerID,
    NewOwner:      newOwnerID,
    TransferDate:  time.Now(),
    Reason:        "Sale",
    OccurredAt:    time.Now(),
}
```

**Consumed By**:
- Financial service (transfer revenue accounts)
- Rental service (update lease ownership)
- Notification service (notify both parties)
- Audit service (record transfer)

---

### 5. property.status_changed

**Description**: Fired when property operational status changes

**Payload Structure**:
```go
type PropertyStatusChangedEvent struct {
    PropertyID     domain.ID
    TenantID       domain.ID
    UserID         domain.ID
    PreviousStatus string
    NewStatus      string
    Reason         string
    OccurredAt     time.Time
}
```

**Status Values**:
- `active` - Property is operational
- `inactive` - Property is not in use
- `sold` - Property has been sold
- `under_maintenance` - Temporary unavailability
- `pending_approval` - Awaiting verification

**Consumed By**:
- Listing service (update listing status)
- Rental service (handle active leases)
- Search indexer (update availability)

---

### 6. property.media_added

**Description**: Fired when media (photos, documents) is attached to a property

**Payload Structure**:
```go
type PropertyMediaAddedEvent struct {
    PropertyID domain.ID
    TenantID   domain.ID
    UserID     domain.ID
    MediaID    domain.ID
    MediaType  string // "photo", "document", "video", "floor_plan"
    URL        string
    Metadata   map[string]interface{}
    OccurredAt time.Time
}
```

**Consumed By**:
- Listing service (update listing media)
- Search indexer (index for image search)
- CDN service (cache media)

---

### 7. property.media_removed

**Description**: Fired when media is removed from a property

**Payload Structure**:
```go
type PropertyMediaRemovedEvent struct {
    PropertyID domain.ID
    TenantID   domain.ID
    UserID     domain.ID
    MediaID    domain.ID
    Reason     string
    OccurredAt time.Time
}
```

**Consumed By**:
- Listing service (remove from listings)
- CDN service (invalidate cache)
- Storage service (schedule deletion)

---

## Event Flows

### Flow 1: New Property Onboarding

```
User Action: Create Property
    ↓
[1] property.registered
    ↓
    ├─→ Listing Service
    │   └─→ [2] listing.created
    │
    ├─→ Search Indexer
    │   └─→ Add to search index
    │
    └─→ Notification Service
        └─→ Send confirmation email
```

### Flow 2: Property Sale and Ownership Transfer

```
User Action: Transfer Ownership
    ↓
[1] property.ownership_transferred
    ↓
    ├─→ Financial Service
    │   ├─→ [2] revenue.account_transferred
    │   └─→ [3] commission.calculated
    │
    ├─→ Rental Service
    │   └─→ Update lease ownership
    │
    └─→ Notification Service
        ├─→ Notify previous owner
        └─→ Notify new owner
```

### Flow 3: Property Deletion

```
User Action: Delete Property
    ↓
[1] property.deleted
    ↓
    ├─→ Listing Service
    │   └─→ [2] listing.deactivated
    │
    ├─→ Rental Service
    │   └─→ [3] lease.terminated (if active)
    │
    ├─→ Financial Service
    │   └─→ Close accounts
    │
    └─→ Search Indexer
        └─→ Remove from index
```

---

## Usage Examples

### Publishing Property Events

```go
package property

import (
    "context"
    "maagi/internal/shared/domain"
)

type PropertyService struct {
    eventBus domain.EventBus
    repo     PropertyRepository
}

func (s *PropertyService) RegisterProperty(ctx context.Context, req RegisterPropertyRequest) error {
    // 1. Create property entity
    property := NewProperty(req)

    // 2. Add domain event
    event := NewPropertyRegisteredEvent(property)
    property.AddEvent(event)

    // 3. Save in transaction
    err := s.repo.Save(ctx, property)
    if err != nil {
        return err
    }

    // 4. Publish domain events (automatic via infrastructure)
    // Events are published after successful transaction

    return nil
}
```

### Consuming Property Events

```go
package listing

import (
    "context"
    "maagi/internal/shared/domain"
)

type PropertyEventHandler struct {
    listingService *ListingService
    logger         domain.Logger
}

func (h *PropertyEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    switch evt := event.(type) {
    case *PropertyRegisteredEvent:
        return h.handlePropertyRegistered(ctx, evt)
    case *PropertyDeletedEvent:
        return h.handlePropertyDeleted(ctx, evt)
    case *PropertyOwnershipTransferredEvent:
        return h.handleOwnershipTransferred(ctx, evt)
    default:
        h.logger.Warn("Unknown event type",
            domain.Field{Key: "type", Value: event.GetEventType()})
        return nil
    }
}

func (h *PropertyEventHandler) handlePropertyRegistered(ctx context.Context, evt *PropertyRegisteredEvent) error {
    // Create default listing for new property
    listing := NewDefaultListing(evt.PropertyID, evt.OwnerID)
    return h.listingService.CreateListing(ctx, listing)
}
```

---

## Integration Points

### Downstream Dependencies

| Module | Events Consumed | Purpose |
|--------|----------------|---------|
| **Listing** | `property.registered`, `property.updated`, `property.deleted` | Sync listings with property data |
| **Rental** | `property.ownership_transferred`, `property.deleted` | Update lease ownership, handle terminations |
| **Financial** | `property.ownership_transferred` | Transfer revenue accounts |
| **Search** | `property.registered`, `property.updated`, `property.deleted` | Maintain search index |
| **Notification** | All events | Send relevant notifications |

### Upstream Dependencies

| Module | Events Published | Trigger |
|--------|-----------------|---------|
| **Import** | `import.completed` | Triggers bulk `property.registered` events |
| **User** | `user.deleted` | May trigger `property.ownership_transferred` |

---

## Best Practices

### 1. Use Transactions with Outbox Pattern

```go
// GOOD: Event saved in same transaction as property
func (s *PropertyService) RegisterProperty(ctx context.Context, req RegisterPropertyRequest) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // Save property
        property := NewProperty(req)
        if err := tx.Create(property).Error; err != nil {
            return err
        }

        // Save event to outbox (guaranteed consistency)
        event := NewPropertyRegisteredEvent(property)
        if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
            return err
        }

        return nil
    })
}
```

### 2. Include Rich Context in Events

```go
// GOOD: Comprehensive event data
event := &PropertyRegisteredEvent{
    PropertyID:   propertyID,
    TenantID:     tenantID,
    UserID:       userID,
    OwnerID:      ownerID,
    Address:      fullAddress,
    PropertyType: propertyType,
    Metadata: map[string]interface{}{
        "source":      "api",
        "import_batch": batchID,
        "correlation_id": correlationID,
    },
}

// BAD: Minimal event data
event := &PropertyRegisteredEvent{
    PropertyID: propertyID,
}
```

### 3. Handle Idempotency in Consumers

```go
// GOOD: Idempotent handler using inbox pattern
func (h *PropertyEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "PropertyEventHandler",
        event.GetEventType(),
        event.GetPayload(),
        func(ctx context.Context) error {
            // Business logic here
            return h.processEvent(ctx, event)
        },
    )
}
```

### 4. Version Events for Schema Evolution

```go
// Support multiple event versions
switch event.GetVersion() {
case "1.0":
    return h.handlePropertyRegisteredV1(ctx, event)
case "2.0":
    return h.handlePropertyRegisteredV2(ctx, event)
default:
    return fmt.Errorf("unsupported event version: %s", event.GetVersion())
}
```

---

## Troubleshooting

### Common Issues

#### Issue: Property registered but listing not created

**Symptoms**: Property exists but no corresponding listing

**Causes**:
- Listing service consumer not running
- Event processing failure
- Network partition

**Resolution**:
1. Check consumer status: `GET /api/v1/events/catalog/health`
2. Check NATS stream: `GET /api/v1/events/catalog/streams/property-events`
3. Replay event if needed (manual recovery)

#### Issue: Duplicate property.registered events

**Symptoms**: Multiple registrations for same property

**Causes**:
- Retry without idempotency check
- Event replay without inbox pattern

**Resolution**:
1. Implement inbox pattern in consumers
2. Use `ProcessIdempotent()` for all handlers
3. Check inbox table: `SELECT * FROM messaging.event_inbox WHERE event_type = 'property.registered'`

---

## Monitoring

### Key Metrics

```promql
# Property registration rate
rate(nats_events_published_total{event_type="property.registered"}[5m])

# Property event errors
nats_events_publish_errors_total{event_type=~"property.*"}

# Property event consumption lag
nats_events_consumption_lag_seconds{event_type=~"property.*"}
```

### Alerts

```yaml
# Alert on high property event errors
- alert: HighPropertyEventErrors
  expr: rate(nats_events_publish_errors_total{event_type=~"property.*"}[5m]) > 0.1
  for: 5m
  annotations:
    summary: "High property event error rate"
```

---

## See Also

- [Event Catalog](../event-catalog.md) - Complete event reference
- [Listing Events](./listing-events.md) - Related listing events
- [Outbox Pattern](../patterns/outbox-pattern.md) - Transactional event publishing
- [Inbox Pattern](../patterns/inbox-pattern.md) - Idempotent event consumption

---

**Last Updated**: 2025-11-08
**Version**: 1.0
