# MAAGI Event Catalog

**Last Updated**: 2025-11-25
**Version**: 1.1
**Status**: Production Ready

---

## Table of Contents

1. [Overview](#overview)
2. [Event System Architecture](#event-system-architecture)
3. [Event Categories](#event-categories)
4. [Event Registry](#event-registry)
5. [Stream Configuration](#stream-configuration)
6. [Event Discovery API](#event-discovery-api)
7. [Monitoring and Observability](#monitoring-and-observability)
8. [Quick Reference](#quick-reference)

---

## Overview

The MAAGI Event Catalog provides a comprehensive registry of all domain events in the system. This catalog enables:

- **Event Discovery**: Find and understand available events across all modules
- **Type Safety**: Validate event types before publishing
- **Documentation**: Self-documenting event-driven architecture
- **Monitoring**: Track event usage and health metrics
- **Developer Experience**: Easy exploration and integration

### Key Features

- ✅ **150+ Registered Events** across 12 business domains
- ✅ **Configuration-Based Streams** via JSON configuration
- ✅ **REST API** for runtime event discovery
- ✅ **Prometheus Metrics** for monitoring
- ✅ **Distributed Tracing** with OpenTelemetry
- ✅ **Thread-Safe** event registry with zero performance overhead
- ✅ **Transactional Outbox Pattern** for guaranteed event delivery

---

## Event System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      MAAGI Event System                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────┐      ┌──────────────┐      ┌──────────────┐  │
│  │   Producer   │──┬──▶│ Event Bus    │──┬──▶│  Consumer    │  │
│  │   Service    │  │   │ (NATS JS)    │  │   │   Handler    │  │
│  └──────────────┘  │   └──────────────┘  │   └──────────────┘  │
│                    │                     │                      │
│                    │   ┌──────────────┐  │                      │
│                    └──▶│ Outbox Store │  │                      │
│                        └──────────────┘  │                      │
│                                          │                      │
│                        ┌──────────────┐  │                      │
│                        │ Inbox Store  │◀─┘                      │
│                        └──────────────┘                         │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Event Registry & Configuration               │  │
│  │  - 150+ Event Types                                       │  │
│  │  - 12 Streams (Property, Financial, Rental, Owner, etc.) │  │
│  │  - Type Validation                                        │  │
│  │  - Schema Documentation                                   │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Observability Layer                          │  │
│  │  - Prometheus Metrics (20+ metrics)                       │  │
│  │  - OpenTelemetry Tracing                                  │  │
│  │  - Health Monitoring                                      │  │
│  │  - Grafana Dashboard                                      │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Component Responsibilities

| Component | Responsibility | File Location |
|-----------|---------------|---------------|
| **Event Registry** | Type registration and validation | `internal/shared/infrastructure/events/event_registry.go` |
| **Stream Config** | JetStream stream configuration | `configs/event_streams.json` |
| **Event Bus** | Event publishing and routing | `internal/shared/infrastructure/events/nats_event_bus.go` |
| **Outbox Store** | Transactional event persistence | `internal/shared/infrastructure/messaging/outbox/store.go` |
| **Inbox Store** | Idempotent event processing | `internal/shared/infrastructure/messaging/inbox/store.go` |
| **Metrics** | Prometheus monitoring | `internal/shared/infrastructure/events/metrics.go` |
| **Tracer** | Distributed tracing | `internal/shared/infrastructure/events/tracing.go` |
| **Catalog API** | Event discovery endpoints | `internal/shared/interfaces/http/event_catalog_handler.go` |

---

## Event Categories

The MAAGI event system organizes events into 12 business domain categories:

### 1. Property Events (7 events)
**Stream**: `property-events`
**Description**: Property lifecycle and ownership events

| Event Type | Description | Version |
|------------|-------------|---------|
| `property.registered` | New property added to system | 1.0 |
| `property.updated` | Property details modified | 1.0 |
| `property.deleted` | Property removed from system | 1.0 |
| `property.ownership_transferred` | Property ownership changed | 1.0 |
| `property.status_changed` | Property status updated | 1.0 |
| `property.media_added` | Media attached to property | 1.0 |
| `property.media_removed` | Media removed from property | 1.0 |

### 2. Listing Events (5 events)
**Stream**: `listing-events`
**Description**: Property listing and marketing events

| Event Type | Description | Version |
|------------|-------------|---------|
| `listing.created` | New listing published | 1.0 |
| `listing.updated` | Listing details changed | 1.0 |
| `listing.activated` | Listing made active | 1.0 |
| `listing.deactivated` | Listing made inactive | 1.0 |
| `listing.deleted` | Listing removed | 1.0 |

### 3. User Events (29 events)
**Stream**: `user-events`
**Description**: User account, profile, role management, and team invitation events

| Event Type | Description | Version |
|------------|-------------|---------|
| `user.registered` | New user account created | 1.0 |
| `user.activated` | User account activated | 1.0 |
| `user.deactivated` | User account deactivated | 1.0 |
| `user.suspended` | User account suspended | 1.0 |
| `user.password_changed` | User password updated | 1.0 |
| `user.profile_updated` | User profile modified | 1.0 |
| `user.email_verified` | Email verification completed | 1.0 |
| `user.logged_in` | User logged in successfully | 1.0 |
| `user.role_added` | Role granted to user | 1.0 |
| `user.role_removed` | Role removed from user | 1.0 |
| `user.provisioned` | User provisioned from tenant creation | 1.0 |
| `user.primary_role_changed` | User's primary role changed | 1.0 |
| `user.invitation.created` | Team invitation sent | 1.0 |
| `user.invitation.accepted` | Team invitation accepted | 1.0 |
| `user.invitation.revoked` | Team invitation revoked | 1.0 |
| `user.role.created` | Role created by user module | 1.0 |
| `user.role.updated` | Role updated by user module | 1.0 |
| `user.role.deleted` | Role deleted by user module | 1.0 |
| `user.role.permission_added` | Permission added to role | 1.0 |
| `user.role.permission_removed` | Permission removed from role | 1.0 |
| `user.policy.created` | Policy created | 1.0 |
| `user.policy.activated` | Policy activated | 1.0 |
| `user.policy.deactivated` | Policy deactivated | 1.0 |

### 4. Auth Events (12 events)
**Stream**: `auth-events`
**Description**: Role-based access control and policy events

| Event Type | Description | Version |
|------------|-------------|---------|
| `role.created` | New role created | 1.0 |
| `role.updated` | Role permissions modified | 1.0 |
| `role.deleted` | Role removed from system | 1.0 |
| `role.permission-added` | Permission added to role | 1.0 |
| `role.permission-removed` | Permission removed from role | 1.0 |
| `role.hierarchy_changed` | Role hierarchy modified | 1.0 |
| `role.department_changed` | Role department assignment changed | 1.0 |
| `role.category_changed` | Role category changed | 1.0 |
| `role.ui_profile_changed` | Role UI profile changed | 1.0 |
| `policy.created` | New policy created | 1.0 |
| `policy.activated` | Policy activated | 1.0 |
| `policy.deactivated` | Policy deactivated | 1.0 |

### 5. Financial Events (22 events)
**Stream**: `financial-events`
**Description**: Payments, invoices, and financial transactions

| Event Type | Description | Version |
|------------|-------------|---------|
| `invoice.created` | New invoice generated | 1.0 |
| `invoice.updated` | Invoice details modified | 1.0 |
| `invoice.sent` | Invoice sent to recipient | 1.0 |
| `invoice.paid` | Invoice payment received | 1.0 |
| `invoice.voided` | Invoice cancelled | 1.0 |
| `invoice.overdue` | Invoice past due date | 1.0 |
| `payment.received` | Payment recorded | 1.0 |
| `payment.processed` | Payment processed | 1.0 |
| `payment.failed` | Payment processing failed | 1.0 |
| `payment.refunded` | Payment refunded | 1.0 |
| `transaction.created` | Financial transaction logged | 1.0 |
| `transaction.updated` | Transaction modified | 1.0 |
| `commission.calculated` | Commission computed | 1.0 |
| `commission.paid` | Commission disbursed | 1.0 |
| `revenue.recorded` | Revenue entry created | 1.0 |
| `expense.recorded` | Expense entry created | 1.0 |
| `tax.calculated` | Tax amount computed | 1.0 |
| `tax.filed` | Tax filing submitted | 1.0 |
| `tax.payment_made` | Tax payment completed | 1.0 |
| `bank_account.linked` | Bank account connected | 1.0 |
| `bank_account.verified` | Bank account verified | 1.0 |
| `financial.report_generated` | Financial report created | 1.0 |

### 6. Rental Events (24 events)
**Stream**: `rental-events`
**Description**: Lease management, prospect lifecycle, and tenant operations

| Event Type | Description | Version |
|------------|-------------|---------|
| `rental.lease.created` | New lease agreement | 1.0 |
| `rental.lease.activated` | Lease made active | 1.0 |
| `rental.lease.signed` | Lease signed by parties | 1.0 |
| `rental.lease.terminated` | Lease ended | 1.0 |
| `rental.lease.renewed` | Lease term extended | 1.0 |
| `rental.lease.expiration_warning` | Lease expiration approaching | 1.0 |
| `rental.prospect.created` | New rental prospect | 1.0 |
| `rental.prospect.approved` | Prospect approved after vetting | 1.0 |
| `rental.prospect.rejected` | Prospect rejected during vetting | 1.0 |
| `rental.application.submitted` | Rental application filed | 1.0 |
| `rental.vetting.workflow_started` | Vetting workflow started | 1.0 |
| `rental.vetting.workflow_completed` | Vetting workflow completed | 1.0 |
| `rental.renter.activated` | Prospect became active renter | 1.0 |
| `rental.payment.due` | Rent payment is due | 1.0 |
| `rental.payment.overdue` | Payment is overdue | 1.0 |
| `rental.payment.received` | Payment received | 1.0 |
| `rental.tenant.move_in` | Tenant moved in | 1.0 |
| `rental.tenant.move_out` | Tenant moved out | 1.0 |
| `rental.property.status_changed` | Property status changed | 1.0 |
| `rental.maintenance.requested` | Maintenance requested for rental | 1.0 |
| `rental.bulk_import.progress` | Batch import progress | 1.0 |
| `rental.bulk_import.completed` | Batch import finished | 1.0 |
| `rental.document.uploaded` | Document uploaded | 1.0 |
| `rental.document.verified` | Document verified | 1.0 |

### 7. Tenant Events (11 events)
**Stream**: `tenant-events`
**Description**: Multi-tenancy and organization events

| Event Type | Description | Version |
|------------|-------------|---------|
| `tenant.created` | New organization created | 1.0 |
| `tenant.updated` | Organization modified | 1.0 |
| `tenant.activated` | Organization activated | 1.0 |
| `tenant.deactivated` | Organization deactivated | 1.0 |
| `tenant.deleted` | Organization removed | 1.0 |
| `tenant.subscription_started` | Subscription begun | 1.0 |
| `tenant.subscription_renewed` | Subscription extended | 1.0 |
| `tenant.subscription_cancelled` | Subscription ended | 1.0 |
| `tenant.settings_updated` | Settings changed | 1.0 |
| `tenant.user_invited` | User invited to org | 1.0 |
| `tenant.user_removed` | User removed from org | 1.0 |

### 8. Import Events (4 events)
**Stream**: `import-events`
**Description**: Data import and migration events

| Event Type | Description | Version |
|------------|-------------|---------|
| `import.started` | Import process started | 1.0 |
| `import.completed` | Import finished successfully | 1.0 |
| `import.failed` | Import encountered error | 1.0 |
| `import.validated` | Import data validated | 1.0 |

### 9. KPI Events (5 events)
**Stream**: `kpi-events`
**Description**: Key performance indicator events

| Event Type | Description | Version |
|------------|-------------|---------|
| `kpi.calculated` | KPI metric computed | 1.0 |
| `kpi.threshold_exceeded` | KPI threshold breached | 1.0 |
| `kpi.report_generated` | KPI report created | 1.0 |
| `kpi.dashboard_updated` | Dashboard refreshed | 1.0 |
| `kpi.alert_triggered` | KPI alert fired | 1.0 |

### 10. Maintenance Events (17 events)
**Stream**: `maintenance-events`
**Description**: Property maintenance and work orders

| Event Type | Description | Version |
|------------|-------------|---------|
| `maintenance.request_created` | New maintenance request | 1.0 |
| `maintenance.request_assigned` | Request assigned to vendor | 1.0 |
| `maintenance.request_started` | Work started | 1.0 |
| `maintenance.request_completed` | Work finished | 1.0 |
| `maintenance.request_cancelled` | Request cancelled | 1.0 |
| `maintenance.request_updated` | Request modified | 1.0 |
| `maintenance.inspection_scheduled` | Inspection planned | 1.0 |
| `maintenance.inspection_completed` | Inspection done | 1.0 |
| `maintenance.work_order_created` | Work order issued | 1.0 |
| `maintenance.work_order_approved` | Order approved | 1.0 |
| `maintenance.work_order_rejected` | Order rejected | 1.0 |
| `maintenance.vendor_assigned` | Vendor selected | 1.0 |
| `maintenance.vendor_removed` | Vendor unassigned | 1.0 |
| `maintenance.cost_estimated` | Cost estimate provided | 1.0 |
| `maintenance.payment_processed` | Payment completed | 1.0 |
| `maintenance.recurring_scheduled` | Recurring work scheduled | 1.0 |
| `maintenance.emergency_reported` | Emergency work reported | 1.0 |

### 11. Owner Events (13 events)
**Stream**: `owner-events`
**Description**: Property owner lifecycle and management agreement events

| Event Type | Description | Version |
|------------|-------------|---------|
| `owner.created` | New property owner created | 1.0 |
| `owner.status_changed` | Owner status changed | 1.0 |
| `owner.verified` | Owner identity verified | 1.0 |
| `owner.contact_updated` | Owner contact info updated | 1.0 |
| `owner.agreement.created` | Management agreement created | 1.0 |
| `owner.agreement.submitted_for_signature` | Agreement submitted for signature | 1.0 |
| `owner.agreement.signed_by_owner` | Agreement signed by owner | 1.0 |
| `owner.agreement.signed_by_agency` | Agreement signed by agency | 1.0 |
| `owner.agreement.activated` | Agreement activated | 1.0 |
| `owner.agreement.terminated` | Agreement terminated | 1.0 |
| `owner.agreement.expired` | Agreement expired | 1.0 |
| `owner.agreement.property_added` | Property added to agreement | 1.0 |
| `owner.agreement.property_removed` | Property removed from agreement | 1.0 |

### 12. Activation Events (6 events)
**Stream**: `activation-events`
**Description**: User account activation and code management events

| Event Type | Description | Version |
|------------|-------------|---------|
| `activation_code.created` | Activation code generated | 1.0 |
| `activation_code.used` | Activation code used successfully | 1.0 |
| `activation_code.expired` | Activation code expired | 1.0 |
| `activation_code.revoked` | Activation code revoked | 1.0 |
| `activation_code.attempt_failed` | Activation code validation failed | 1.0 |
| `activation_code.suspended` | Activation code suspended (too many failures) | 1.0 |

---

## Event Registry

### Overview

The Event Registry is a central, thread-safe repository of all event type definitions in the system. It provides:

- **Type Validation**: Ensures only registered events can be published
- **Version Management**: Supports event schema evolution
- **Discovery**: Enables runtime event exploration
- **Documentation**: Self-documenting event catalog

### Registration Process

Events are registered at application startup:

```go
// Automatic registration from configuration
func (bus *NATSEventBus) setupStreamsFromConfig() error {
    config, err := bus.configLoader.LoadConfiguration()
    // ... load config

    for eventType, eventCfg := range config.EventTypes {
        def := &EventTypeDefinition{
            EventType:     eventType,
            Category:      eventCfg.Category,
            Version:       eventCfg.Version,
            Description:   eventCfg.Description,
            StreamName:    eventCfg.Stream,
            PayloadSchema: eventCfg.PayloadSchema,
        }

        bus.eventRegistry.RegisterEventType(def)
    }
}
```

### EventTypeDefinition Structure

```go
type EventTypeDefinition struct {
    EventType     string                 // e.g., "property.registered"
    Category      string                 // e.g., "property"
    Version       string                 // e.g., "1.0"
    Description   string                 // Human-readable description
    StreamName    string                 // Target JetStream stream
    PayloadSchema map[string]interface{} // JSON schema (optional)
    CreatedAt     time.Time
    UpdatedAt     time.Time
}
```

### Thread Safety

The registry uses `sync.RWMutex` for concurrent access:

```go
type EventRegistry struct {
    eventTypes map[string]*EventTypeDefinition
    mu         sync.RWMutex
}

// Read operations use RLock
func (r *EventRegistry) GetEventType(eventType string) (*EventTypeDefinition, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    // ...
}

// Write operations use Lock
func (r *EventRegistry) RegisterEventType(def *EventTypeDefinition) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    // ...
}
```

---

## Stream Configuration

### Configuration File Structure

Events and streams are configured via JSON: `configs/event_streams.json`

```json
{
  "version": "1.0",
  "streams": [
    {
      "name": "property-events",
      "description": "Property lifecycle and ownership events",
      "subjects": ["property.*"],
      "retention_policy": "limits",
      "max_messages": 1000000,
      "max_age_hours": 2160,
      "max_bytes": 1073741824,
      "storage_type": "file",
      "replicas": 1,
      "discard_policy": "old"
    }
  ],
  "event_types": {
    "property.registered": {
      "category": "property",
      "version": "1.0",
      "description": "Fired when a new property is registered",
      "stream": "property-events",
      "consumers": ["property-indexer", "notification-service"]
    }
  }
}
```

### Stream Retention Policies

| Policy | Description | Use Case |
|--------|-------------|----------|
| `limits` | Keep until limits reached | Most events (default) |
| `interest` | Keep while consumers subscribed | Temporary events |
| `workqueue` | Delete after consumption | One-time processing |

### Storage Types

| Type | Description | Performance |
|------|-------------|-------------|
| `file` | Persistent disk storage | High durability, moderate speed |
| `memory` | In-memory storage | High speed, low durability |

---

## Event Discovery API

### Available Endpoints

The Event Catalog API provides 9 REST endpoints for event discovery:

#### 1. List All Event Types
```http
GET /api/v1/events/catalog/types
```

**Response**:
```json
{
  "success": true,
  "message": "Event types retrieved successfully",
  "data": {
    "event_types": [
      {
        "event_type": "property.registered",
        "category": "property",
        "version": "1.0",
        "description": "Emitted when a new property is registered in the system",
        "stream_name": "property-events",
        "created_at": "2025-11-25T10:00:00Z",
        "updated_at": "2025-11-25T10:00:00Z"
      }
    ],
    "count": 150
  }
}
```

#### 2. Get Specific Event Type
```http
GET /api/v1/events/catalog/types/:eventType
```

**Example**: `GET /api/v1/events/catalog/types/property.registered`

#### 3. List All Categories
```http
GET /api/v1/events/catalog/categories
```

**Response**:
```json
{
  "success": true,
  "data": {
    "categories": [
      "property", "listing", "user", "auth", "financial",
      "rental", "tenant", "import", "kpi", "maintenance",
      "owner", "activation"
    ],
    "count": 12
  }
}
```

#### 4. List Events by Category
```http
GET /api/v1/events/catalog/categories/:category/types
```

**Example**: `GET /api/v1/events/catalog/categories/property/types`

#### 5. List All Streams
```http
GET /api/v1/events/catalog/streams
```

#### 6. Get Stream Information
```http
GET /api/v1/events/catalog/streams/:streamName
```

#### 7. Get Statistics
```http
GET /api/v1/events/catalog/stats
```

**Response**:
```json
{
  "success": true,
  "data": {
    "total_event_types": 150,
    "total_categories": 12,
    "total_streams": 12,
    "events_by_category": {
      "property": 7,
      "listing": 5,
      "user": 29,
      "auth": 12,
      "financial": 22,
      "rental": 24,
      "tenant": 11,
      "import": 4,
      "kpi": 5,
      "maintenance": 17,
      "owner": 13,
      "activation": 6
    }
  }
}
```

#### 8. Health Check
```http
GET /api/v1/events/catalog/health
```

#### 9. Search Event Types
```http
GET /api/v1/events/catalog/search?q=property
```

---

## Monitoring and Observability

### Prometheus Metrics

The event system exposes 20+ Prometheus metrics:

#### Publishing Metrics
- `nats_events_published_total` - Counter of published events
- `nats_events_publish_duration_seconds` - Histogram of publish latency
- `nats_events_publish_errors_total` - Counter of publish errors
- `nats_events_publish_size_bytes` - Histogram of message sizes

#### Consumption Metrics
- `nats_events_consumed_total` - Counter of consumed events
- `nats_events_consumption_duration_seconds` - Histogram of consumption latency
- `nats_events_consumption_errors_total` - Counter of consumption errors
- `nats_events_consumption_lag_seconds` - Gauge of consumption lag

#### Stream Health Metrics
- `nats_events_streams_active` - Gauge of active streams
- `nats_events_stream_messages_total` - Gauge of messages per stream
- `nats_events_stream_consumers_active` - Gauge of consumers per stream
- `nats_events_stream_bytes_total` - Gauge of bytes per stream

#### Registry Metrics
- `nats_events_event_types_registered` - Gauge of registered event types
- `nats_events_event_categories_total` - Gauge of event categories
- `nats_events_registry_operations_total` - Counter of registry operations

### Grafana Dashboard

A production-ready Grafana dashboard is available at:
- **File**: `configs/grafana-dashboard-nats-events.json`
- **Panels**: 10 visualization panels
- **Auto-refresh**: Every 10 seconds
- **Time window**: Last 15 minutes

### Distributed Tracing

OpenTelemetry tracing provides end-to-end visibility:

```go
// Tracing is automatically enabled when configured
tracer := events.NewEventTracer(events.TracingConfig{
    Enabled:     true,
    ServiceName: "maagi-events",
})

// Traces propagate through the entire event flow:
// 1. Publish span (producer)
// 2. NATS message transport (W3C trace context)
// 3. Consume span (consumer)
// 4. Process span (handler)
// 5. Inbox/Outbox spans (idempotency)
```

**Trace Attributes**:
- `event.type`, `event.id`, `event.timestamp`
- `aggregate.type`, `aggregate.id`
- `messaging.system` = "nats"
- `messaging.destination` = stream name
- `tenant.id`, `user.id`

---

## Quick Reference

### Common Tasks

#### Publish an Event
```go
event := &PropertyRegisteredEvent{
    PropertyID: propertyID,
    // ... event data
}

err := eventBus.Publish(ctx, event)
```

#### Subscribe to Events
```go
handler := &MyEventHandler{}
err := eventBus.Subscribe(ctx, "property.registered", handler)
```

#### Check if Event Type Exists
```go
registry := eventBus.GetEventRegistry()
exists := registry.IsEventTypeRegistered("property.registered")
```

#### Get Event Statistics
```go
stats := registry.GetStats()
fmt.Printf("Total events: %d\n", stats["total_event_types"])
```

### Configuration Files

| File | Purpose |
|------|---------|
| `configs/event_streams.json` | Stream and event configuration |
| `configs/event_streams.schema.json` | JSON schema validation |
| `configs/grafana-dashboard-nats-events.json` | Monitoring dashboard |

### Key Files

| Component | File Path |
|-----------|-----------|
| Event Registry | `internal/shared/infrastructure/events/event_registry.go` |
| Event Bus | `internal/shared/infrastructure/events/nats_event_bus.go` |
| Stream Config | `internal/shared/infrastructure/events/stream_config_loader.go` |
| Catalog API | `internal/shared/interfaces/http/event_catalog_handler.go` |
| Metrics | `internal/shared/infrastructure/events/metrics.go` |
| Tracing | `internal/shared/infrastructure/events/tracing.go` |

---

## See Also

- [Module-Specific Event Guides](./modules/README.md)
- [Event Pattern Guides](./patterns/README.md)
- [NATS Event-Driven Architecture](../architecture/nats-event-driven-architecture.md)
- [Enhancement Implementation Progress](../implementation/refactoring/nats-events/08-enhancement-progress-tracker.md)

---

**Document Version**: 1.1
**Last Review**: 2025-11-25
**Next Review**: 2025-12-25
