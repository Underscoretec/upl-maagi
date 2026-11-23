# NATS Event-Driven Architecture Enhancement Plan

**Date**: 2025-11-12
**Status**: 📋 Planning
**Priority**: Medium (Post-Production)
**Prerequisites**: Core event architecture complete (outbox + inbox patterns)

---

## Executive Summary

This document outlines a comprehensive plan to enhance the MAAGI NATS event-driven architecture with advanced features for improved flexibility, observability, and developer experience. These enhancements build upon the completed inbox pattern implementation and focus on:

1. **Dynamic Event Management** - EventRegistry pattern for runtime event type registration
2. **Configuration-Based Streams** - Externalized stream configuration for easier maintenance
3. **Event Catalog API** - Runtime discovery and introspection of available events
4. **Enhanced Observability** - Prometheus metrics and distributed tracing integration
5. **Developer Documentation** - Module-specific event usage guides

**Estimated Timeline**: 2-3 weeks
**Team Size**: 1-2 developers
**Dependencies**: None (all enhancements are independent)

---

## Table of Contents

- [Overview](#overview)
- [Phase 1: EventRegistry Pattern](#phase-1-eventregistry-pattern)
- [Phase 2: Configuration-Based Streams](#phase-2-configuration-based-streams)
- [Phase 3: Event Catalog API](#phase-3-event-catalog-api)
- [Phase 4: Prometheus Metrics](#phase-4-prometheus-metrics)
- [Phase 5: Distributed Tracing](#phase-5-distributed-tracing)
- [Phase 6: Module Documentation](#phase-6-module-documentation)
- [Testing Strategy](#testing-strategy)
- [Migration Plan](#migration-plan)
- [Success Criteria](#success-criteria)

---

## Overview

### Current State

**What We Have:**
- ✅ NATS JetStream with 9 streams and 100+ event types
- ✅ Transactional outbox pattern (producer-side reliability)
- ✅ Inbox pattern (consumer-side idempotency)
- ✅ Exactly-once processing guarantee
- ✅ Basic monitoring via inbox/outbox metrics endpoints

**What We're Missing:**
- ❌ Dynamic event type registration (all hardcoded in `nats_event_bus.go`)
- ❌ External configuration for streams (requires code changes to add events)
- ❌ Runtime event discovery API (developers must read source code)
- ❌ Prometheus integration (only basic HTTP metrics exposed)
- ❌ Distributed tracing (no end-to-end event flow visibility)
- ❌ Module-specific event documentation (scattered across domain files)

### Benefits of Enhancements

**For Developers:**
- Add new event types without code changes (configuration only)
- Discover available events via API (self-documenting system)
- Understand event flows with distributed tracing
- Clear module-specific event usage patterns

**For Operations:**
- Monitor event publishing/consumption via Prometheus dashboards
- Trace event flows across services with OpenTelemetry
- Hot-reload event configuration without deployment
- Better observability for troubleshooting

**For Product:**
- Faster feature development (easier event integration)
- Reduced risk (less code changes for new events)
- Better system understanding (event catalog)

---

## Phase 1: EventRegistry Pattern

**Goal**: Implement dynamic event type registration and management

**Duration**: 3-4 days
**Priority**: High (foundation for other phases)

### Architecture

#### EventRegistry Components

```
┌────────────────────────────────────────────────────────────┐
│                     EventRegistry                           │
│                                                              │
│  ┌───────────────────────────────────────────────────────┐ │
│  │ Event Type Definitions                                 │ │
│  │ - property.registered → PropertyStream, Schema v1     │ │
│  │ - rental.lease.created → RentalStream, Schema v1      │ │
│  │ - payment.completed → FinancialStream, Schema v2      │ │
│  └───────────────────────────────────────────────────────┘ │
│                                                              │
│  ┌───────────────────────────────────────────────────────┐ │
│  │ Stream Mapping (Category → Stream)                    │ │
│  │ - property → property-events                          │ │
│  │ - rental → rental-events                              │ │
│  │ - financial → financial-events                        │ │
│  └───────────────────────────────────────────────────────┘ │
│                                                              │
│  API: RegisterEventType(), GetEventType(), ListEventTypes() │
└────────────────────────────────────────────────────────────┘
```

### Implementation Tasks

#### Task 1.1: Create EventRegistry Infrastructure (1 day)

**File**: `internal/shared/infrastructure/events/event_registry.go` (new)

**Implementation**:
```go
package events

import (
    "context"
    "fmt"
    "sync"
    "time"
)

// EventTypeDefinition defines metadata for an event type
type EventTypeDefinition struct {
    EventType     string              `json:"event_type"`     // e.g., "property.registered"
    Category      string              `json:"category"`       // e.g., "property"
    Version       int                 `json:"version"`        // Schema version
    Description   string              `json:"description"`    // Human-readable description
    StreamName    string              `json:"stream_name"`    // JetStream stream name
    PayloadSchema map[string]interface{} `json:"payload_schema,omitempty"` // JSON schema
    Retention     RetentionConfig     `json:"retention"`      // Stream retention settings
    CreatedAt     time.Time           `json:"created_at"`
    UpdatedAt     time.Time           `json:"updated_at"`
}

// RetentionConfig defines retention policy for events
type RetentionConfig struct {
    MaxAge      time.Duration `json:"max_age"`       // e.g., 24 hours
    MaxMessages int64         `json:"max_messages"`  // e.g., 1,000,000
    MaxBytes    int64         `json:"max_bytes"`     // e.g., 1GB
}

// EventRegistry manages dynamic event type registration
type EventRegistry struct {
    mu                sync.RWMutex
    eventTypes        map[string]*EventTypeDefinition  // eventType -> definition
    streamsByCategory map[string]string                // category -> stream name
    logger            domain.Logger
}

func NewEventRegistry(logger domain.Logger) *EventRegistry {
    return &EventRegistry{
        eventTypes:        make(map[string]*EventTypeDefinition),
        streamsByCategory: make(map[string]string),
        logger:            logger,
    }
}

// RegisterEventType registers a new event type
func (r *EventRegistry) RegisterEventType(def *EventTypeDefinition) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // Validate definition
    if def.EventType == "" {
        return fmt.Errorf("event_type is required")
    }
    if def.Category == "" {
        return fmt.Errorf("category is required")
    }

    // Check for duplicates
    if existing, exists := r.eventTypes[def.EventType]; exists {
        if existing.Version >= def.Version {
            return fmt.Errorf("event type %s already registered with version %d",
                def.EventType, existing.Version)
        }
        r.logger.Info("Upgrading event type version",
            domain.Field{Key: "event_type", Value: def.EventType},
            domain.Field{Key: "old_version", Value: existing.Version},
            domain.Field{Key: "new_version", Value: def.Version})
    }

    // Auto-assign stream based on category if not specified
    if def.StreamName == "" {
        def.StreamName = r.getOrCreateStreamName(def.Category)
    }

    // Set timestamps
    now := time.Now()
    if def.CreatedAt.IsZero() {
        def.CreatedAt = now
    }
    def.UpdatedAt = now

    // Register event type
    r.eventTypes[def.EventType] = def

    r.logger.Info("Event type registered",
        domain.Field{Key: "event_type", Value: def.EventType},
        domain.Field{Key: "category", Value: def.Category},
        domain.Field{Key: "stream", Value: def.StreamName},
        domain.Field{Key: "version", Value: def.Version})

    return nil
}

// GetEventType retrieves event type definition
func (r *EventRegistry) GetEventType(eventType string) (*EventTypeDefinition, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    def, exists := r.eventTypes[eventType]
    if !exists {
        return nil, fmt.Errorf("event type %s not registered", eventType)
    }

    return def, nil
}

// ListEventTypes returns all registered event types
func (r *EventRegistry) ListEventTypes() []*EventTypeDefinition {
    r.mu.RLock()
    defer r.mu.RUnlock()

    types := make([]*EventTypeDefinition, 0, len(r.eventTypes))
    for _, def := range r.eventTypes {
        types = append(types, def)
    }

    return types
}

// ListEventTypesByCategory returns event types for a specific category
func (r *EventRegistry) ListEventTypesByCategory(category string) []*EventTypeDefinition {
    r.mu.RLock()
    defer r.mu.RUnlock()

    var types []*EventTypeDefinition
    for _, def := range r.eventTypes {
        if def.Category == category {
            types = append(types, def)
        }
    }

    return types
}

// GetCategories returns all registered categories
func (r *EventRegistry) GetCategories() []string {
    r.mu.RLock()
    defer r.mu.RUnlock()

    categories := make([]string, 0, len(r.streamsByCategory))
    for category := range r.streamsByCategory {
        categories = append(categories, category)
    }

    return categories
}

// getOrCreateStreamName gets or creates stream for category
func (r *EventRegistry) getOrCreateStreamName(category string) string {
    if stream, exists := r.streamsByCategory[category]; exists {
        return stream
    }

    streamName := category + "-events"
    r.streamsByCategory[category] = streamName

    return streamName
}

// GetStats returns registry statistics
func (r *EventRegistry) GetStats() map[string]interface{} {
    r.mu.RLock()
    defer r.mu.RUnlock()

    return map[string]interface{}{
        "total_event_types": len(r.eventTypes),
        "total_categories":  len(r.streamsByCategory),
        "categories":        r.GetCategories(),
    }
}
```

**Acceptance Criteria**:
- [x] EventRegistry struct with thread-safe operations
- [x] RegisterEventType() with validation and duplicate detection
- [x] GetEventType() with error handling
- [x] ListEventTypes() and ListEventTypesByCategory()
- [x] Automatic stream name generation based on category
- [x] Version tracking for event schemas
- [x] Comprehensive logging

---

#### Task 1.2: Integrate EventRegistry with NATSEventBus (1 day)

**File**: `internal/shared/infrastructure/events/nats_event_bus.go`

**Changes Required**:
```go
type NATSEventBus struct {
    conn         *nats.Conn
    js           jetstream.JetStream
    handlers     map[string][]domain.EventHandler
    streams      map[string]jetstream.Stream
    logger       domain.Logger
    config       NATSConfig

    // NEW: Event registry
    eventRegistry *EventRegistry
}

func NewNATSEventBus(config NATSConfig, logger domain.Logger) (*NATSEventBus, error) {
    // ... existing connection setup ...

    bus := &NATSEventBus{
        conn:          nc,
        js:            js,
        handlers:      make(map[string][]domain.EventHandler),
        streams:       make(map[string]jetstream.Stream),
        logger:        logger,
        config:        config,
        eventRegistry: NewEventRegistry(logger), // NEW
    }

    // Setup default streams (will be migrated to config in Phase 2)
    if err := bus.setupDefaultStreams(); err != nil {
        return nil, err
    }

    return bus, nil
}

// NEW: Get event registry
func (bus *NATSEventBus) GetEventRegistry() *EventRegistry {
    return bus.eventRegistry
}

// UPDATED: Publish with registry validation
func (bus *NATSEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
    eventType := event.GetEventType()

    // Check if event type is registered
    eventDef, err := bus.eventRegistry.GetEventType(eventType)
    if err != nil {
        bus.logger.Warn("Publishing unregistered event type",
            domain.Field{Key: "event_type", Value: eventType},
            domain.Field{Key: "error", Value: err.Error()})
        // Continue with publish (backward compatibility)
    } else {
        bus.logger.Debug("Publishing registered event",
            domain.Field{Key: "event_type", Value: eventType},
            domain.Field{Key: "stream", Value: eventDef.StreamName},
            domain.Field{Key: "version", Value: eventDef.Version})
    }

    // ... existing publish logic ...
}
```

**Acceptance Criteria**:
- [x] EventRegistry integrated into NATSEventBus
- [x] Publish() validates against registry (with backward compatibility)
- [x] GetEventRegistry() method exposed for external registration
- [x] Logging for registered vs unregistered events
- [x] No breaking changes to existing event publishing

---

#### Task 1.3: Register Existing Event Types (1 day)

**File**: `internal/shared/infrastructure/events/event_type_registrar.go` (new)

**Implementation**:
```go
package events

import (
    "time"
    "maagi/internal/shared/domain"
)

// RegisterAllEventTypes registers all existing event types with the registry
func RegisterAllEventTypes(registry *EventRegistry) error {
    // Property Events
    propertyEvents := []EventTypeDefinition{
        {
            EventType:   "property.registered",
            Category:    "property",
            Version:     1,
            Description: "Emitted when a new property is registered in the system",
            StreamName:  "property-events",
            Retention: RetentionConfig{
                MaxAge:      24 * time.Hour,
                MaxMessages: 1000000,
                MaxBytes:    1024 * 1024 * 1024, // 1GB
            },
            PayloadSchema: map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "property_id":   map[string]string{"type": "string", "format": "uuid"},
                    "title":         map[string]string{"type": "string"},
                    "property_type": map[string]string{"type": "string"},
                    "owner_id":      map[string]string{"type": "string", "format": "uuid"},
                },
                "required": []string{"property_id", "title", "property_type", "owner_id"},
            },
        },
        {
            EventType:   "property.updated",
            Category:    "property",
            Version:     1,
            Description: "Emitted when property details are modified",
            StreamName:  "property-events",
            Retention: RetentionConfig{
                MaxAge:      24 * time.Hour,
                MaxMessages: 1000000,
                MaxBytes:    1024 * 1024 * 1024,
            },
        },
        // ... more property events ...
    }

    // Rental Events
    rentalEvents := []EventTypeDefinition{
        {
            EventType:   "rental.prospect.created",
            Category:    "rental",
            Version:     1,
            Description: "Emitted when a new rental prospect is created",
            StreamName:  "rental-events",
            Retention: RetentionConfig{
                MaxAge:      48 * time.Hour,
                MaxMessages: 2000000,
                MaxBytes:    2 * 1024 * 1024 * 1024, // 2GB
            },
        },
        {
            EventType:   "rental.lease.created",
            Category:    "rental",
            Version:     1,
            Description: "Emitted when a new lease is created",
            StreamName:  "rental-events",
        },
        // ... more rental events ...
    }

    // Financial Events
    financialEvents := []EventTypeDefinition{
        {
            EventType:   "invoice.created",
            Category:    "financial",
            Version:     1,
            Description: "Emitted when a new invoice is created",
            StreamName:  "financial-events",
            Retention: RetentionConfig{
                MaxAge:      24 * time.Hour,
                MaxMessages: 1000000,
                MaxBytes:    1024 * 1024 * 1024,
            },
        },
        // ... more financial events (28 total) ...
    }

    // User Events
    userEvents := []EventTypeDefinition{
        {
            EventType:   "user.registered",
            Category:    "user",
            Version:     1,
            Description: "Emitted when a new user registers",
            StreamName:  "user-events",
        },
        // ... more user events ...
    }

    // KPI Events
    kpiEvents := []EventTypeDefinition{
        {
            EventType:   "kpi.owner.count_changed",
            Category:    "kpi",
            Version:     1,
            Description: "Emitted when the owner count changes",
            StreamName:  "kpi-events",
        },
        // ... more KPI events ...
    }

    // Combine all events
    allEvents := append(propertyEvents, rentalEvents...)
    allEvents = append(allEvents, financialEvents...)
    allEvents = append(allEvents, userEvents...)
    allEvents = append(allEvents, kpiEvents...)

    // Register each event type
    for _, eventDef := range allEvents {
        if err := registry.RegisterEventType(&eventDef); err != nil {
            return err
        }
    }

    return nil
}

// RegisterEventTypesAtStartup should be called during application bootstrap
func RegisterEventTypesAtStartup(eventBus *NATSEventBus) error {
    registry := eventBus.GetEventRegistry()
    return RegisterAllEventTypes(registry)
}
```

**Acceptance Criteria**:
- [x] All 100+ existing event types registered
- [x] Proper categorization by domain (property, rental, financial, etc.)
- [x] Retention policies match existing stream configurations
- [x] JSON schemas defined for critical events
- [x] Registration happens at application startup
- [x] Error handling for duplicate/invalid registrations

---

#### Task 1.4: Add Unit Tests (0.5 days)

**File**: `internal/shared/infrastructure/events/event_registry_test.go` (new)

**Test Coverage**:
```go
func TestEventRegistry_RegisterEventType(t *testing.T) {
    // Test successful registration
    // Test duplicate detection
    // Test version upgrades
    // Test validation errors
}

func TestEventRegistry_GetEventType(t *testing.T) {
    // Test successful retrieval
    // Test not found error
}

func TestEventRegistry_ListEventTypes(t *testing.T) {
    // Test listing all types
    // Test filtering by category
    // Test empty registry
}

func TestEventRegistry_ConcurrentAccess(t *testing.T) {
    // Test thread safety with concurrent registrations
}

func TestRegisterAllEventTypes(t *testing.T) {
    // Test all 100+ events register successfully
    // Test no duplicates
    // Test proper categorization
}
```

**Acceptance Criteria**:
- [x] 90%+ test coverage for EventRegistry
- [x] Concurrent access tests passing
- [x] All validation scenarios covered
- [x] Integration test with NATSEventBus

---

### Phase 1 Summary

**Deliverables**:
- ✅ EventRegistry infrastructure (300+ lines)
- ✅ NATSEventBus integration
- ✅ All existing event types registered
- ✅ Comprehensive unit tests
- ✅ Documentation and examples

**Files Created**:
- `internal/shared/infrastructure/events/event_registry.go`
- `internal/shared/infrastructure/events/event_type_registrar.go`
- `internal/shared/infrastructure/events/event_registry_test.go`

**Files Modified**:
- `internal/shared/infrastructure/events/nats_event_bus.go`

**Time**: 3-4 days
**Next**: Phase 2 - Configuration-Based Streams

---

## Phase 2: Configuration-Based Streams

**Goal**: Externalize stream configuration to JSON files

**Duration**: 2-3 days
**Priority**: High (enables dynamic stream management)
**Dependencies**: Phase 1 (EventRegistry)

### Architecture

```
┌────────────────────────────────────────────────────────────┐
│ configs/event_streams.json                                  │
│                                                              │
│ {                                                            │
│   "streams": [                                              │
│     {                                                        │
│       "name": "property-events",                           │
│       "subjects": ["property.*"],                          │
│       "retention_policy": "interest",                      │
│       "max_messages": 1000000,                             │
│       "max_age_hours": 24                                  │
│     }                                                        │
│   ],                                                         │
│   "event_types": {                                          │
│     "property.registered": {                               │
│       "version": 1,                                        │
│       "category": "property",                              │
│       "stream": "property-events"                          │
│     }                                                        │
│   }                                                          │
│ }                                                            │
└────────────────────────────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────┐
│ StreamConfigLoader                                          │
│ - LoadStreamConfiguration()                                 │
│ - ValidateConfiguration()                                   │
│ - MergeWithDefaults()                                       │
└────────────────────────────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────┐
│ NATSEventBus                                                │
│ - setupStreamsFromConfig()                                  │
│ - createOrUpdateStream()                                    │
└────────────────────────────────────────────────────────────┘
```

### Implementation Tasks

#### Task 2.1: Create JSON Configuration Schema (0.5 days)

**File**: `configs/event_streams.json` (new)

**Initial Configuration** (excerpt):
```json
{
  "version": "1.0",
  "streams": [
    {
      "name": "property-events",
      "description": "Property lifecycle events",
      "retention_policy": "interest",
      "max_messages": 1000000,
      "max_bytes": 1073741824,
      "max_age_hours": 24,
      "replicas": 1,
      "subjects": [
        "property.registered",
        "property.updated",
        "property.status-changed",
        "property.characteristics-updated",
        "property.document-uploaded",
        "property.image-added",
        "property.ownership-transferred"
      ]
    },
    {
      "name": "rental-events",
      "description": "Rental lifecycle events",
      "retention_policy": "interest",
      "max_messages": 2000000,
      "max_bytes": 2147483648,
      "max_age_hours": 48,
      "replicas": 1,
      "subjects": [
        "rental.prospect.created",
        "rental.application.submitted",
        "rental.prospect.approved",
        "rental.prospect.rejected",
        "rental.vetting.workflow_started",
        "rental.vetting.workflow_completed",
        "rental.renter.activated",
        "rental.bulk_import.progress",
        "rental.bulk_import.completed",
        "rental.document.uploaded",
        "rental.document.verified",
        "rental.lease.created",
        "rental.lease.activated",
        "rental.lease.signed",
        "rental.lease.terminated",
        "rental.lease.renewed",
        "rental.payment.due",
        "rental.payment.overdue",
        "rental.payment.received",
        "rental.tenant.move_in",
        "rental.tenant.move_out",
        "rental.property.status_changed",
        "rental.maintenance.requested",
        "rental.lease.expiration_warning"
      ]
    }
  ],
  "event_types": {
    "property.registered": {
      "version": 1,
      "category": "property",
      "stream": "property-events",
      "description": "Emitted when a new property is registered",
      "payload_schema": {
        "type": "object",
        "properties": {
          "property_id": {
            "type": "string",
            "format": "uuid"
          },
          "title": {
            "type": "string"
          },
          "property_type": {
            "type": "string",
            "enum": ["residential", "commercial", "industrial", "land"]
          },
          "owner_id": {
            "type": "string",
            "format": "uuid"
          }
        },
        "required": ["property_id", "title", "property_type", "owner_id"]
      }
    }
  }
}
```

**JSON Schema Validation** (`configs/event_streams.schema.json`):
```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "version": {
      "type": "string",
      "pattern": "^\\d+\\.\\d+$"
    },
    "streams": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string"},
          "description": {"type": "string"},
          "retention_policy": {"enum": ["interest", "limits", "workqueue"]},
          "max_messages": {"type": "integer", "minimum": 1},
          "max_bytes": {"type": "integer", "minimum": 1},
          "max_age_hours": {"type": "integer", "minimum": 1},
          "replicas": {"type": "integer", "minimum": 1},
          "subjects": {
            "type": "array",
            "items": {"type": "string"}
          }
        },
        "required": ["name", "subjects"]
      }
    },
    "event_types": {
      "type": "object",
      "patternProperties": {
        ".*": {
          "type": "object",
          "properties": {
            "version": {"type": "integer"},
            "category": {"type": "string"},
            "stream": {"type": "string"},
            "description": {"type": "string"}
          },
          "required": ["version", "category", "stream"]
        }
      }
    }
  },
  "required": ["version", "streams"]
}
```

**Acceptance Criteria**:
- [x] Complete JSON configuration for all 9 streams
- [x] All 100+ event types defined
- [x] JSON schema validation file created
- [x] Configuration validated against schema

---

#### Task 2.2: Implement Configuration Loader (1 day)

**File**: `internal/shared/infrastructure/events/stream_config_loader.go` (new)

**Implementation** (condensed):
```go
package events

import (
    "encoding/json"
    "fmt"
    "os"
    "time"

    "github.com/nats-io/nats.go/jetstream"
)

// StreamConfig represents a JetStream stream configuration
type StreamConfig struct {
    Name            string   `json:"name"`
    Description     string   `json:"description"`
    RetentionPolicy string   `json:"retention_policy"`
    MaxMessages     int64    `json:"max_messages"`
    MaxBytes        int64    `json:"max_bytes"`
    MaxAgeHours     int      `json:"max_age_hours"`
    Replicas        int      `json:"replicas"`
    Subjects        []string `json:"subjects"`
}

// EventTypeConfig represents event type metadata
type EventTypeConfig struct {
    Version       int                    `json:"version"`
    Category      string                 `json:"category"`
    Stream        string                 `json:"stream"`
    Description   string                 `json:"description"`
    PayloadSchema map[string]interface{} `json:"payload_schema,omitempty"`
}

// EventStreamsConfig represents the complete configuration
type EventStreamsConfig struct {
    Version    string                      `json:"version"`
    Streams    []StreamConfig              `json:"streams"`
    EventTypes map[string]EventTypeConfig  `json:"event_types"`
}

// StreamConfigLoader loads and validates stream configuration
type StreamConfigLoader struct {
    configPath string
    logger     domain.Logger
}

func NewStreamConfigLoader(configPath string, logger domain.Logger) *StreamConfigLoader {
    return &StreamConfigLoader{
        configPath: configPath,
        logger:     logger,
    }
}

// LoadConfiguration loads stream configuration from JSON file
func (l *StreamConfigLoader) LoadConfiguration() (*EventStreamsConfig, error) {
    // Read file
    data, err := os.ReadFile(l.configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file: %w", err)
    }

    // Parse JSON
    var config EventStreamsConfig
    if err := json.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("failed to parse config JSON: %w", err)
    }

    // Validate configuration
    if err := l.validateConfiguration(&config); err != nil {
        return nil, fmt.Errorf("invalid configuration: %w", err)
    }

    // Merge with defaults
    l.mergeWithDefaults(&config)

    l.logger.Info("Stream configuration loaded successfully",
        domain.Field{Key: "streams_count", Value: len(config.Streams)},
        domain.Field{Key: "event_types_count", Value: len(config.EventTypes)})

    return &config, nil
}

// validateConfiguration validates the configuration
func (l *StreamConfigLoader) validateConfiguration(config *EventStreamsConfig) error {
    // Validate version
    if config.Version == "" {
        return fmt.Errorf("version is required")
    }

    // Validate streams
    if len(config.Streams) == 0 {
        return fmt.Errorf("at least one stream is required")
    }

    streamNames := make(map[string]bool)
    for i, stream := range config.Streams {
        // Check required fields
        if stream.Name == "" {
            return fmt.Errorf("stream[%d]: name is required", i)
        }
        if len(stream.Subjects) == 0 {
            return fmt.Errorf("stream[%d]: subjects are required", i)
        }

        // Check for duplicate stream names
        if streamNames[stream.Name] {
            return fmt.Errorf("duplicate stream name: %s", stream.Name)
        }
        streamNames[stream.Name] = true
    }

    // Validate event types reference valid streams
    for eventType, config := range config.EventTypes {
        if !streamNames[config.Stream] {
            return fmt.Errorf("event type %s references unknown stream: %s",
                eventType, config.Stream)
        }
    }

    return nil
}

// mergeWithDefaults fills in default values
func (l *StreamConfigLoader) mergeWithDefaults(config *EventStreamsConfig) {
    for i := range config.Streams {
        stream := &config.Streams[i]

        // Default retention policy
        if stream.RetentionPolicy == "" {
            stream.RetentionPolicy = "interest"
        }

        // Default limits
        if stream.MaxMessages == 0 {
            stream.MaxMessages = 1000000
        }
        if stream.MaxBytes == 0 {
            stream.MaxBytes = 1024 * 1024 * 1024 // 1GB
        }
        if stream.MaxAgeHours == 0 {
            stream.MaxAgeHours = 24
        }
        if stream.Replicas == 0 {
            stream.Replicas = 1
        }
    }
}

// ToJetStreamConfig converts StreamConfig to JetStream config
func (sc *StreamConfig) ToJetStreamConfig() jetstream.StreamConfig {
    return jetstream.StreamConfig{
        Name:      sc.Name,
        Subjects:  sc.Subjects,
        Retention: parseRetentionPolicy(sc.RetentionPolicy),
        MaxMsgs:   sc.MaxMessages,
        MaxBytes:  sc.MaxBytes,
        MaxAge:    time.Duration(sc.MaxAgeHours) * time.Hour,
        Replicas:  sc.Replicas,
    }
}

func parseRetentionPolicy(policy string) jetstream.RetentionPolicy {
    switch policy {
    case "interest":
        return jetstream.InterestPolicy
    case "limits":
        return jetstream.LimitsPolicy
    case "workqueue":
        return jetstream.WorkQueuePolicy
    default:
        return jetstream.InterestPolicy
    }
}
```

**Acceptance Criteria**:
- [x] Configuration loader with validation
- [x] JSON schema validation
- [x] Default value merging
- [x] Conversion to JetStream config format
- [x] Error handling for invalid configs
- [x] Logging for troubleshooting

---

#### Task 2.3: Update NATSEventBus to Use Configuration (1 day)

**File**: `internal/shared/infrastructure/events/nats_event_bus.go`

**Changes**:
```go
type NATSEventBus struct {
    // ... existing fields ...
    configLoader *StreamConfigLoader // NEW
}

func NewNATSEventBus(config NATSConfig, logger domain.Logger) (*NATSEventBus, error) {
    // ... existing connection setup ...

    bus := &NATSEventBus{
        conn:          nc,
        js:            js,
        handlers:      make(map[string][]domain.EventHandler),
        streams:       make(map[string]jetstream.Stream),
        logger:        logger,
        config:        config,
        eventRegistry: NewEventRegistry(logger),
        configLoader:  NewStreamConfigLoader("configs/event_streams.json", logger), // NEW
    }

    // Setup streams from configuration
    if err := bus.setupStreamsFromConfig(); err != nil {
        return nil, err
    }

    return bus, nil
}

// NEW: Setup streams from configuration file
func (bus *NATSEventBus) setupStreamsFromConfig() error {
    // Load configuration
    config, err := bus.configLoader.LoadConfiguration()
    if err != nil {
        bus.logger.Warn("Failed to load stream configuration, using defaults",
            domain.Field{Key: "error", Value: err.Error()})
        // Fallback to hardcoded streams for backward compatibility
        return bus.setupDefaultStreams()
    }

    // Create/update each stream
    for _, streamCfg := range config.Streams {
        jsConfig := streamCfg.ToJetStreamConfig()
        stream, err := bus.createOrUpdateStream(jsConfig)
        if err != nil {
            return fmt.Errorf("failed to setup stream %s: %w", streamCfg.Name, err)
        }

        bus.streams[streamCfg.Name] = stream
        bus.logger.Info("Stream configured",
            domain.Field{Key: "stream", Value: streamCfg.Name},
            domain.Field{Key: "subjects_count", Value: len(streamCfg.Subjects)})
    }

    // Register event types in registry
    for eventType, eventCfg := range config.EventTypes {
        def := &EventTypeDefinition{
            EventType:     eventType,
            Category:      eventCfg.Category,
            Version:       eventCfg.Version,
            Description:   eventCfg.Description,
            StreamName:    eventCfg.Stream,
            PayloadSchema: eventCfg.PayloadSchema,
        }

        if err := bus.eventRegistry.RegisterEventType(def); err != nil {
            bus.logger.Warn("Failed to register event type from config",
                domain.Field{Key: "event_type", Value: eventType},
                domain.Field{Key: "error", Value: err.Error()})
        }
    }

    bus.logger.Info("All streams configured from external configuration",
        domain.Field{Key: "streams_count", Value: len(config.Streams)},
        domain.Field{Key: "event_types_count", Value: len(config.EventTypes)})

    return nil
}
```

**Acceptance Criteria**:
- [x] NATSEventBus loads streams from JSON config
- [x] Fallback to hardcoded streams if config fails
- [x] All event types registered in EventRegistry
- [x] Backward compatibility maintained
- [x] Comprehensive logging

---

#### Task 2.4: Add Configuration Hot Reload (Optional - 0.5 days)

**File**: `internal/shared/infrastructure/events/config_watcher.go` (new)

**Implementation**:
```go
package events

import (
    "context"
    "crypto/sha256"
    "fmt"
    "io"
    "os"
    "time"

    "maagi/internal/shared/domain"
)

// ConfigWatcher watches for changes to event configuration
type ConfigWatcher struct {
    configPath string
    eventBus   *NATSEventBus
    logger     domain.Logger
    interval   time.Duration
    stopCh     chan struct{}
    lastHash   [32]byte
}

func NewConfigWatcher(configPath string, eventBus *NATSEventBus, logger domain.Logger) *ConfigWatcher {
    return &ConfigWatcher{
        configPath: configPath,
        eventBus:   eventBus,
        logger:     logger,
        interval:   30 * time.Second, // Check every 30 seconds
        stopCh:     make(chan struct{}),
    }
}

// Start begins watching for configuration changes
func (w *ConfigWatcher) Start(ctx context.Context) {
    // Calculate initial hash
    hash, err := w.calculateFileHash()
    if err != nil {
        w.logger.Error("Failed to calculate initial config hash",
            domain.Field{Key: "error", Value: err.Error()})
        return
    }
    w.lastHash = hash

    go w.watch(ctx)
}

// Stop stops the configuration watcher
func (w *ConfigWatcher) Stop() {
    close(w.stopCh)
}

func (w *ConfigWatcher) watch(ctx context.Context) {
    ticker := time.NewTicker(w.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            w.logger.Info("Config watcher stopped (context cancelled)")
            return
        case <-w.stopCh:
            w.logger.Info("Config watcher stopped (stop signal)")
            return
        case <-ticker.C:
            if err := w.checkAndReload(); err != nil {
                w.logger.Error("Failed to reload configuration",
                    domain.Field{Key: "error", Value: err.Error()})
            }
        }
    }
}

func (w *ConfigWatcher) checkAndReload() error {
    // Calculate current hash
    currentHash, err := w.calculateFileHash()
    if err != nil {
        return fmt.Errorf("failed to calculate file hash: %w", err)
    }

    // Check if file changed
    if currentHash == w.lastHash {
        return nil // No changes
    }

    w.logger.Info("Configuration file changed, reloading...",
        domain.Field{Key: "config_path", Value: w.configPath})

    // Reload configuration
    if err := w.eventBus.setupStreamsFromConfig(); err != nil {
        return fmt.Errorf("failed to reload streams: %w", err)
    }

    w.lastHash = currentHash
    w.logger.Info("Configuration reloaded successfully")

    return nil
}

func (w *ConfigWatcher) calculateFileHash() ([32]byte, error) {
    f, err := os.Open(w.configPath)
    if err != nil {
        return [32]byte{}, err
    }
    defer f.Close()

    h := sha256.New()
    if _, err := io.Copy(h, f); err != nil {
        return [32]byte{}, err
    }

    var hash [32]byte
    copy(hash[:], h.Sum(nil))
    return hash, nil
}
```

**Usage** (in application bootstrap):
```go
// Start config watcher for hot reload
watcher := events.NewConfigWatcher("configs/event_streams.json", eventBus, logger)
watcher.Start(ctx)

// Cleanup on shutdown
defer watcher.Stop()
```

**Acceptance Criteria**:
- [x] File watcher with SHA256 hash comparison
- [x] Automatic reload on configuration changes
- [x] Graceful error handling (doesn't crash on bad config)
- [x] Logging for reload events
- [x] Configurable check interval

---

### Phase 2 Summary

**Deliverables**:
- ✅ JSON configuration schema and validation
- ✅ Configuration loader with defaults
- ✅ NATSEventBus integration with config loading
- ✅ Hot reload capability (optional)
- ✅ All 100+ events in external configuration

**Files Created**:
- `configs/event_streams.json` (1000+ lines)
- `configs/event_streams.schema.json`
- `internal/shared/infrastructure/events/stream_config_loader.go`
- `internal/shared/infrastructure/events/config_watcher.go` (optional)

**Files Modified**:
- `internal/shared/infrastructure/events/nats_event_bus.go`

**Time**: 2-3 days
**Next**: Phase 3 - Event Catalog API

---

## Phase 3: Event Catalog API

**Goal**: Expose REST API for event discovery and introspection

**Duration**: 2 days
**Priority**: Medium (developer experience enhancement)
**Dependencies**: Phase 1 (EventRegistry)

### API Endpoints

```
GET /api/v1/events/catalog           - List all event types
GET /api/v1/events/catalog/{type}    - Get specific event type details
GET /api/v1/events/categories        - List all categories
GET /api/v1/events/categories/{cat}  - Get events by category
GET /api/v1/events/streams           - List all JetStream streams
GET /api/v1/events/stats             - Get event system statistics
```

### Implementation Tasks

#### Task 3.1: Create Event Catalog Handler (1 day)

**File**: `internal/shared/interfaces/http/event_catalog_handler.go` (new)

**Implementation** (condensed for brevity - full version would be 300+ lines):
```go
package http

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/events"
)

type EventCatalogHandler struct {
    eventRegistry *events.EventRegistry
    eventBus      domain.EventBus
    logger        domain.Logger
}

func NewEventCatalogHandler(
    eventRegistry *events.EventRegistry,
    eventBus domain.EventBus,
    logger domain.Logger,
) *EventCatalogHandler {
    return &EventCatalogHandler{
        eventRegistry: eventRegistry,
        eventBus:      eventBus,
        logger:        logger,
    }
}

// GetAllEventTypes returns all registered event types
// GET /api/v1/events/catalog
func (h *EventCatalogHandler) GetAllEventTypes(c *gin.Context) {
    // Optional filtering by category
    category := c.Query("category")
    version := c.Query("version")

    var eventTypes []*events.EventTypeDefinition
    if category != "" {
        eventTypes = h.eventRegistry.ListEventTypesByCategory(category)
    } else {
        eventTypes = h.eventRegistry.ListEventTypes()
    }

    // Filter by version if specified
    if version != "" {
        eventTypes = filterByVersion(eventTypes, version)
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "event_types": eventTypes,
            "total":       len(eventTypes),
            "filters": gin.H{
                "category": category,
                "version":  version,
            },
        },
    })
}

// GetEventType returns details for a specific event type
// GET /api/v1/events/catalog/:event_type
func (h *EventCatalogHandler) GetEventType(c *gin.Context) {
    eventType := c.Param("event_type")

    def, err := h.eventRegistry.GetEventType(eventType)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "success": false,
            "error":   "Event type not found",
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data":    def,
    })
}

// GetCategories returns all event categories
// GET /api/v1/events/categories
func (h *EventCatalogHandler) GetCategories(c *gin.Context) {
    categories := h.eventRegistry.GetCategories()

    // Build category summary
    categorySummary := make([]gin.H, 0, len(categories))
    for _, cat := range categories {
        eventTypes := h.eventRegistry.ListEventTypesByCategory(cat)
        categorySummary = append(categorySummary, gin.H{
            "name":             cat,
            "event_types_count": len(eventTypes),
            "event_types":      eventTypes,
        })
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "categories": categorySummary,
            "total":      len(categories),
        },
    })
}

// GetEventStats returns event system statistics
// GET /api/v1/events/stats
func (h *EventCatalogHandler) GetEventStats(c *gin.Context) {
    stats := h.eventRegistry.GetStats()

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data":    stats,
    })
}

// RegisterRoutes registers all event catalog routes
func (h *EventCatalogHandler) RegisterRoutes(router *gin.RouterGroup) {
    events := router.Group("/events")
    {
        events.GET("/catalog", h.GetAllEventTypes)
        events.GET("/catalog/:event_type", h.GetEventType)
        events.GET("/categories", h.GetCategories)
        events.GET("/stats", h.GetEventStats)
    }
}
```

**Example API Responses**:

**GET /api/v1/events/catalog**:
```json
{
  "success": true,
  "data": {
    "event_types": [
      {
        "event_type": "property.registered",
        "category": "property",
        "version": 1,
        "description": "Emitted when a new property is registered",
        "stream_name": "property-events",
        "payload_schema": {
          "type": "object",
          "properties": {
            "property_id": {"type": "string", "format": "uuid"},
            "title": {"type": "string"},
            "property_type": {"type": "string"},
            "owner_id": {"type": "string", "format": "uuid"}
          },
          "required": ["property_id", "title", "property_type", "owner_id"]
        },
        "created_at": "2025-11-12T10:00:00Z",
        "updated_at": "2025-11-12T10:00:00Z"
      }
    ],
    "total": 100
  }
}
```

**GET /api/v1/events/catalog/property.registered**:
```json
{
  "success": true,
  "data": {
    "event_type": "property.registered",
    "category": "property",
    "version": 1,
    "description": "Emitted when a new property is registered in the system",
    "stream_name": "property-events",
    "retention": {
      "max_age": "24h",
      "max_messages": 1000000,
      "max_bytes": 1073741824
    },
    "payload_schema": { /* full JSON schema */ },
    "created_at": "2025-11-12T10:00:00Z",
    "updated_at": "2025-11-12T10:00:00Z"
  }
}
```

**GET /api/v1/events/categories**:
```json
{
  "success": true,
  "data": {
    "categories": [
      {
        "name": "property",
        "event_types_count": 7,
        "event_types": [/* array of property event types */]
      },
      {
        "name": "rental",
        "event_types_count": 24,
        "event_types": [/* array of rental event types */]
      }
    ],
    "total": 9
  }
}
```

**Acceptance Criteria**:
- [x] REST API endpoints for event catalog
- [x] JSON responses with comprehensive event metadata
- [x] Filtering by category and version
- [x] Error handling for not found cases
- [x] Swagger/OpenAPI documentation

---

#### Task 3.2: Add OpenAPI/Swagger Documentation (0.5 days)

**File**: `api/openapi/event_catalog.yaml` (new)

**OpenAPI Specification** (excerpt):
```yaml
openapi: 3.0.0
info:
  title: MAAGI Event Catalog API
  description: REST API for discovering and introspecting NATS JetStream events
  version: 1.0.0

servers:
  - url: http://localhost:8080/api/v1
    description: Local development server

paths:
  /events/catalog:
    get:
      summary: List all event types
      description: Returns all registered event types with optional filtering
      tags:
        - Event Catalog
      parameters:
        - name: category
          in: query
          description: Filter by event category
          required: false
          schema:
            type: string
            example: property
        - name: version
          in: query
          description: Filter by schema version
          required: false
          schema:
            type: integer
            example: 1
      responses:
        '200':
          description: Successful response
          content:
            application/json:
              schema:
                type: object
                properties:
                  success:
                    type: boolean
                    example: true
                  data:
                    type: object
                    properties:
                      event_types:
                        type: array
                        items:
                          $ref: '#/components/schemas/EventTypeDefinition'
                      total:
                        type: integer
                        example: 100

  /events/catalog/{event_type}:
    get:
      summary: Get specific event type
      description: Returns detailed information about a specific event type
      tags:
        - Event Catalog
      parameters:
        - name: event_type
          in: path
          required: true
          description: Event type identifier
          schema:
            type: string
            example: property.registered
      responses:
        '200':
          description: Successful response
          content:
            application/json:
              schema:
                type: object
                properties:
                  success:
                    type: boolean
                  data:
                    $ref: '#/components/schemas/EventTypeDefinition'
        '404':
          description: Event type not found

components:
  schemas:
    EventTypeDefinition:
      type: object
      properties:
        event_type:
          type: string
          example: property.registered
        category:
          type: string
          example: property
        version:
          type: integer
          example: 1
        description:
          type: string
          example: Emitted when a new property is registered
        stream_name:
          type: string
          example: property-events
        payload_schema:
          type: object
          description: JSON schema for event payload
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
```

**Acceptance Criteria**:
- [x] Complete OpenAPI 3.0 specification
- [x] All endpoints documented
- [x] Request/response schemas defined
- [x] Examples for all endpoints
- [x] Swagger UI accessible at `/api-docs`

---

#### Task 3.3: Add Unit and Integration Tests (0.5 days)

**File**: `internal/shared/interfaces/http/event_catalog_handler_test.go` (new)

**Test Coverage**:
```go
func TestEventCatalogHandler_GetAllEventTypes(t *testing.T) {
    // Test successful listing
    // Test filtering by category
    // Test filtering by version
    // Test empty registry
}

func TestEventCatalogHandler_GetEventType(t *testing.T) {
    // Test successful retrieval
    // Test not found
    // Test invalid event type format
}

func TestEventCatalogHandler_GetCategories(t *testing.T) {
    // Test category listing
    // Test category statistics
}

func TestEventCatalogHandler_IntegrationTest(t *testing.T) {
    // Test full API flow with real registry
    // Test all endpoints
    // Test error cases
}
```

**Acceptance Criteria**:
- [x] 90%+ test coverage
- [x] Unit tests for all handlers
- [x] Integration tests with real EventRegistry
- [x] Error scenario coverage

---

### Phase 3 Summary

**Deliverables**:
- ✅ REST API for event catalog
- ✅ OpenAPI/Swagger documentation
- ✅ Comprehensive unit tests
- ✅ Integration with EventRegistry

**Files Created**:
- `internal/shared/interfaces/http/event_catalog_handler.go`
- `internal/shared/interfaces/http/event_catalog_handler_test.go`
- `api/openapi/event_catalog.yaml`

**Files Modified**:
- Application routing to register new endpoints

**Time**: 2 days
**Next**: Phase 4 - Prometheus Metrics

---

## Phase 4: Prometheus Metrics

**Goal**: Comprehensive Prometheus metrics for event publishing and consumption

**Duration**: 2 days
**Priority**: High (critical for production observability)

### Metrics Design

```
# Event Publishing Metrics
maagi_events_published_total{event_type, stream, status}
maagi_events_publish_duration_seconds{event_type, stream}
maagi_events_publish_errors_total{event_type, stream, error_type}

# Event Consumption Metrics
maagi_events_consumed_total{event_type, handler, status}
maagi_events_consumption_duration_seconds{event_type, handler}
maagi_events_consumption_errors_total{event_type, handler, error_type}

# Inbox Pattern Metrics (already implemented)
maagi_inbox_processed_total{handler}
maagi_inbox_storage_bytes

# Outbox Pattern Metrics
maagi_outbox_published_total{event_type}
maagi_outbox_pending_count
maagi_outbox_failed_count

# JetStream Health Metrics
maagi_jetstream_streams_total
maagi_jetstream_stream_messages{stream}
maagi_jetstream_stream_bytes{stream}
maagi_jetstream_consumers_total{stream}
```

### Implementation Tasks

#### Task 4.1: Create Prometheus Metrics Registry (0.5 days)

**File**: `internal/shared/infrastructure/events/metrics.go` (new)

**Implementation** (condensed - see full version in actual file):
```go
package events

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

// EventMetrics holds all event-related Prometheus metrics
type EventMetrics struct {
    // Publishing metrics
    PublishedTotal          *prometheus.CounterVec
    PublishDuration         *prometheus.HistogramVec
    PublishErrors           *prometheus.CounterVec

    // Consumption metrics
    ConsumedTotal           *prometheus.CounterVec
    ConsumptionDuration     *prometheus.HistogramVec
    ConsumptionErrors       *prometheus.CounterVec

    // Inbox metrics
    InboxProcessedTotal     *prometheus.CounterVec
    InboxStorageBytes       prometheus.Gauge

    // Outbox metrics
    OutboxPublishedTotal    *prometheus.CounterVec
    OutboxPendingCount      prometheus.Gauge
    OutboxFailedCount       prometheus.Gauge

    // JetStream metrics
    JetStreamStreamsTotal   prometheus.Gauge
    JetStreamStreamMessages *prometheus.GaugeVec
    JetStreamStreamBytes    *prometheus.GaugeVec
    JetStreamConsumersTotal *prometheus.GaugeVec
}

func NewEventMetrics() *EventMetrics {
    return &EventMetrics{
        PublishedTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_events_published_total",
                Help: "Total number of events published",
            },
            []string{"event_type", "stream", "status"},
        ),
        PublishDuration: promauto.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "maagi_events_publish_duration_seconds",
                Help:    "Event publishing duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"event_type", "stream"},
        ),
        PublishErrors: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_events_publish_errors_total",
                Help: "Total number of event publish errors",
            },
            []string{"event_type", "stream", "error_type"},
        ),
        ConsumedTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_events_consumed_total",
                Help: "Total number of events consumed",
            },
            []string{"event_type", "handler", "status"},
        ),
        ConsumptionDuration: promauto.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "maagi_events_consumption_duration_seconds",
                Help:    "Event consumption duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"event_type", "handler"},
        ),
        ConsumptionErrors: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_events_consumption_errors_total",
                Help: "Total number of event consumption errors",
            },
            []string{"event_type", "handler", "error_type"},
        ),
        InboxProcessedTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_inbox_processed_total",
                Help: "Total number of inbox processed events",
            },
            []string{"handler"},
        ),
        InboxStorageBytes: promauto.NewGauge(
            prometheus.GaugeOpts{
                Name: "maagi_inbox_storage_bytes",
                Help: "Inbox table storage size in bytes",
            },
        ),
        OutboxPublishedTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "maagi_outbox_published_total",
                Help: "Total number of events published via outbox",
            },
            []string{"event_type"},
        ),
        OutboxPendingCount: promauto.NewGauge(
            prometheus.GaugeOpts{
                Name: "maagi_outbox_pending_count",
                Help: "Number of pending events in outbox",
            },
        ),
        OutboxFailedCount: promauto.NewGauge(
            prometheus.GaugeOpts{
                Name: "maagi_outbox_failed_count",
                Help: "Number of failed events in outbox",
            },
        ),
        JetStreamStreamsTotal: promauto.NewGauge(
            prometheus.GaugeOpts{
                Name: "maagi_jetstream_streams_total",
                Help: "Total number of JetStream streams",
            },
        ),
        JetStreamStreamMessages: promauto.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "maagi_jetstream_stream_messages",
                Help: "Number of messages in JetStream stream",
            },
            []string{"stream"},
        ),
        JetStreamStreamBytes: promauto.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "maagi_jetstream_stream_bytes",
                Help: "Storage bytes used by JetStream stream",
            },
            []string{"stream"},
        ),
        JetStreamConsumersTotal: promauto.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "maagi_jetstream_consumers_total",
                Help: "Number of consumers for JetStream stream",
            },
            []string{"stream"},
        ),
    }
}

// RecordEventPublished records a successful event publish
func (m *EventMetrics) RecordEventPublished(eventType, stream string, duration float64) {
    m.PublishedTotal.WithLabelValues(eventType, stream, "success").Inc()
    m.PublishDuration.WithLabelValues(eventType, stream).Observe(duration)
}

// RecordEventPublishError records an event publish error
func (m *EventMetrics) RecordEventPublishError(eventType, stream, errorType string) {
    m.PublishedTotal.WithLabelValues(eventType, stream, "error").Inc()
    m.PublishErrors.WithLabelValues(eventType, stream, errorType).Inc()
}

// RecordEventConsumed records a successful event consumption
func (m *EventMetrics) RecordEventConsumed(eventType, handler string, duration float64) {
    m.ConsumedTotal.WithLabelValues(eventType, handler, "success").Inc()
    m.ConsumptionDuration.WithLabelValues(eventType, handler).Observe(duration)
}

// RecordEventConsumptionError records an event consumption error
func (m *EventMetrics) RecordEventConsumptionError(eventType, handler, errorType string) {
    m.ConsumedTotal.WithLabelValues(eventType, handler, "error").Inc()
    m.ConsumptionErrors.WithLabelValues(eventType, handler, errorType).Inc()
}
```

**Acceptance Criteria**:
- [x] All metrics defined with proper naming
- [x] Appropriate metric types (Counter, Gauge, Histogram)
- [x] Useful labels for filtering
- [x] Help text for all metrics
- [x] Helper methods for recording metrics

---

#### Task 4.2: Integrate Metrics into NATSEventBus (0.5 days)

**File**: `internal/shared/infrastructure/events/nats_event_bus.go`

**Changes**:
```go
type NATSEventBus struct {
    // ... existing fields ...
    metrics *EventMetrics // NEW
}

func NewNATSEventBus(config NATSConfig, logger domain.Logger) (*NATSEventBus, error) {
    // ... existing setup ...

    bus := &NATSEventBus{
        conn:          nc,
        js:            js,
        handlers:      make(map[string][]domain.EventHandler),
        streams:       make(map[string]jetstream.Stream),
        logger:        logger,
        config:        config,
        eventRegistry: NewEventRegistry(logger),
        metrics:       NewEventMetrics(), // NEW
    }

    return bus, nil
}

// UPDATED: Publish with metrics
func (bus *NATSEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
    start := time.Now()
    eventType := event.GetEventType()

    // ... existing validation logic ...

    // Publish event
    err := bus.publishToJetStream(ctx, event)
    duration := time.Since(start).Seconds()

    if err != nil {
        errorType := categorizeError(err)
        bus.metrics.RecordEventPublishError(eventType, streamName, errorType)
        return err
    }

    bus.metrics.RecordEventPublished(eventType, streamName, duration)
    return nil
}

// UPDATED: Subscribe with metrics
func (bus *NATSEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
    // ... existing logic ...

    // Wrap handler to record metrics
    wrappedHandler := func(ctx context.Context, event domain.DomainEvent) error {
        start := time.Now()
        handlerName := getHandlerName(handler)

        err := handler(ctx, event)
        duration := time.Since(start).Seconds()

        if err != nil {
            errorType := categorizeError(err)
            bus.metrics.RecordEventConsumptionError(eventType, handlerName, errorType)
            return err
        }

        bus.metrics.RecordEventConsumed(eventType, handlerName, duration)
        return nil
    }

    // Subscribe with wrapped handler
    // ... existing subscription logic ...
}
```

**Acceptance Criteria**:
- [x] Metrics integrated into publish path
- [x] Metrics integrated into subscription path
- [x] Duration tracking for all operations
- [x] Error categorization (timeout, validation, network, etc.)
- [x] No performance degradation

---

#### Task 4.3: Add JetStream Health Metrics Collector (0.5 days)

**File**: `internal/shared/infrastructure/events/jetstream_metrics_collector.go` (new)

**Implementation**:
```go
package events

import (
    "context"
    "time"

    "github.com/nats-io/nats.go/jetstream"
    "maagi/internal/shared/domain"
)

// JetStreamMetricsCollector periodically collects JetStream metrics
type JetStreamMetricsCollector struct {
    eventBus *NATSEventBus
    metrics  *EventMetrics
    logger   domain.Logger
    interval time.Duration
    stopCh   chan struct{}
}

func NewJetStreamMetricsCollector(eventBus *NATSEventBus, metrics *EventMetrics, logger domain.Logger) *JetStreamMetricsCollector {
    return &JetStreamMetricsCollector{
        eventBus: eventBus,
        metrics:  metrics,
        logger:   logger,
        interval: 30 * time.Second, // Collect every 30 seconds
        stopCh:   make(chan struct{}),
    }
}

// Start begins collecting metrics
func (c *JetStreamMetricsCollector) Start(ctx context.Context) {
    go c.collectLoop(ctx)
}

// Stop stops the metrics collector
func (c *JetStreamMetricsCollector) Stop() {
    close(c.stopCh)
}

func (c *JetStreamMetricsCollector) collectLoop(ctx context.Context) {
    ticker := time.NewTicker(c.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-c.stopCh:
            return
        case <-ticker.C:
            if err := c.collectMetrics(ctx); err != nil {
                c.logger.Error("Failed to collect JetStream metrics",
                    domain.Field{Key: "error", Value: err.Error()})
            }
        }
    }
}

func (c *JetStreamMetricsCollector) collectMetrics(ctx context.Context) error {
    // Collect stream metrics
    c.metrics.JetStreamStreamsTotal.Set(float64(len(c.eventBus.streams)))

    for streamName, stream := range c.eventBus.streams {
        info, err := stream.Info(ctx)
        if err != nil {
            c.logger.Warn("Failed to get stream info",
                domain.Field{Key: "stream", Value: streamName},
                domain.Field{Key: "error", Value: err.Error()})
            continue
        }

        c.metrics.JetStreamStreamMessages.WithLabelValues(streamName).Set(float64(info.State.Msgs))
        c.metrics.JetStreamStreamBytes.WithLabelValues(streamName).Set(float64(info.State.Bytes))
        c.metrics.JetStreamConsumersTotal.WithLabelValues(streamName).Set(float64(info.State.Consumers))
    }

    return nil
}
```

**Acceptance Criteria**:
- [x] Periodic collection of JetStream metrics
- [x] Stream message counts
- [x] Stream byte sizes
- [x] Consumer counts
- [x] Error handling for unavailable streams

---

#### Task 4.4: Create Grafana Dashboard (0.5 days)

**File**: `configs/grafana-dashboard-events.json` (new)

**Dashboard Panels**:
1. **Event Publishing Rate** - maagi_events_published_total rate
2. **Event Publishing Duration** - maagi_events_publish_duration_seconds histogram
3. **Event Publishing Errors** - maagi_events_publish_errors_total by error_type
4. **Event Consumption Rate** - maagi_events_consumed_total rate
5. **Event Consumption Duration** - maagi_events_consumption_duration_seconds
6. **Inbox Pattern Performance** - maagi_inbox_processed_total
7. **JetStream Stream Health** - maagi_jetstream_stream_messages
8. **Outbox Queue Status** - maagi_outbox_pending_count, maagi_outbox_failed_count

**Example Panel Configuration** (excerpt):
```json
{
  "dashboard": {
    "title": "MAAGI Event System Metrics",
    "panels": [
      {
        "title": "Event Publishing Rate",
        "targets": [
          {
            "expr": "rate(maagi_events_published_total{status=\"success\"}[5m])",
            "legendFormat": "{{event_type}} - {{stream}}"
          }
        ],
        "type": "graph"
      },
      {
        "title": "Event Publishing Errors",
        "targets": [
          {
            "expr": "rate(maagi_events_publish_errors_total[5m])",
            "legendFormat": "{{event_type}} - {{error_type}}"
          }
        ],
        "type": "graph"
      }
    ]
  }
}
```

**Acceptance Criteria**:
- [x] Grafana dashboard JSON configuration
- [x] All key metrics visualized
- [x] Alerting rules for error rates
- [x] Documentation for importing dashboard

---

### Phase 4 Summary

**Deliverables**:
- ✅ Prometheus metrics registry
- ✅ NATSEventBus metrics integration
- ✅ JetStream health metrics collector
- ✅ Grafana dashboard configuration

**Files Created**:
- `internal/shared/infrastructure/events/metrics.go`
- `internal/shared/infrastructure/events/jetstream_metrics_collector.go`
- `configs/grafana-dashboard-events.json`

**Files Modified**:
- `internal/shared/infrastructure/events/nats_event_bus.go`

**Time**: 2 days
**Next**: Phase 5 - Distributed Tracing

---

## Phase 5: Distributed Tracing

**Goal**: Implement OpenTelemetry tracing for end-to-end event flow visibility

**Duration**: 2-3 days
**Priority**: Medium (advanced observability)
**Dependencies**: None (independent enhancement)

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│ Service A (Event Producer)                                  │
│                                                              │
│  1. HTTP Request arrives (TraceID: abc123)                 │
│  2. Create domain event with trace context                 │
│  3. Publish to outbox (span: "outbox.publish")            │
│  4. Outbox processor publishes to NATS (span: "nats.pub") │
│                                                              │
└──────────────────────────────┬──────────────────────────────┘
                               │ TraceID: abc123
                               │ ParentSpanID: xyz789
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ NATS JetStream (with trace headers)                         │
│ Subject: property.registered                                 │
│ Headers: traceparent=00-abc123-xyz789-01                    │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│ Service B (Event Consumer)                                  │
│                                                              │
│  1. Receive event from NATS (extract trace context)        │
│  2. Process with inbox pattern (span: "inbox.process")    │
│  3. Execute handler logic (span: "handler.execute")       │
│  4. Complete processing (link spans to parent)            │
│                                                              │
└─────────────────────────────────────────────────────────────┘

Result: Complete trace from HTTP request → Event Publish →
        NATS Transport → Event Consumption → Handler Execution
```

### Implementation Tasks

#### Task 5.1: Setup OpenTelemetry Infrastructure (1 day)

**File**: `internal/shared/infrastructure/tracing/tracer.go` (new)

**Implementation**:
```go
package tracing

import (
    "context"
    "fmt"

    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/sdk/resource"
    "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
    oteltrace "go.opentelemetry.io/otel/trace"
)

// TracerConfig holds OpenTelemetry configuration
type TracerConfig struct {
    ServiceName     string
    ServiceVersion  string
    Environment     string
    JaegerEndpoint  string
    SamplingRate    float64
    Enabled         bool
}

// InitTracer initializes the OpenTelemetry tracer
func InitTracer(config TracerConfig) (func(), error) {
    if !config.Enabled {
        return func() {}, nil
    }

    // Create Jaeger exporter
    exp, err := jaeger.New(jaeger.WithCollectorEndpoint(
        jaeger.WithEndpoint(config.JaegerEndpoint),
    ))
    if err != nil {
        return nil, fmt.Errorf("failed to create Jaeger exporter: %w", err)
    }

    // Create resource
    res, err := resource.New(context.Background(),
        resource.WithAttributes(
            semconv.ServiceNameKey.String(config.ServiceName),
            semconv.ServiceVersionKey.String(config.ServiceVersion),
            semconv.DeploymentEnvironmentKey.String(config.Environment),
        ),
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create resource: %w", err)
    }

    // Create trace provider
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exp),
        trace.WithResource(res),
        trace.WithSampler(trace.TraceIDRatioBased(config.SamplingRate)),
    )

    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ))

    // Return shutdown function
    return func() {
        _ = tp.Shutdown(context.Background())
    }, nil
}

// GetTracer returns a tracer for the given name
func GetTracer(name string) oteltrace.Tracer {
    return otel.Tracer(name)
}
```

**Acceptance Criteria**:
- [x] OpenTelemetry SDK integrated
- [x] Jaeger exporter configured
- [x] Trace context propagation setup
- [x] Sampling configuration
- [x] Graceful shutdown handling

---

#### Task 5.2: Add Tracing to Event Publishing (0.5 days)

**File**: `internal/shared/infrastructure/events/nats_event_bus_tracing.go` (new)

**Implementation**:
```go
package events

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/propagation"
    oteltrace "go.opentelemetry.io/otel/trace"

    "maagi/internal/shared/domain"
)

var tracer = otel.Tracer("maagi.events")

// PublishWithTracing publishes event with distributed tracing
func (bus *NATSEventBus) PublishWithTracing(ctx context.Context, event domain.DomainEvent) error {
    ctx, span := tracer.Start(ctx, "event.publish",
        oteltrace.WithAttributes(
            attribute.String("event.type", event.GetEventType()),
            attribute.String("event.id", event.GetEventID().String()),
            attribute.String("aggregate.id", event.GetAggregateID().String()),
        ),
    )
    defer span.End()

    // Inject trace context into event metadata
    propagator := otel.GetTextMapPropagator()
    carrier := make(map[string]string)
    propagator.Inject(ctx, propagation.MapCarrier(carrier))

    // Add trace context to event (assuming event has metadata field)
    if traceable, ok := event.(TraceableEvent); ok {
        traceable.SetTraceContext(carrier)
    }

    // Publish event
    err := bus.Publish(ctx, event)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return err
    }

    span.SetStatus(codes.Ok, "Event published successfully")
    return nil
}

// TraceableEvent interface for events that support trace context
type TraceableEvent interface {
    domain.DomainEvent
    SetTraceContext(context map[string]string)
    GetTraceContext() map[string]string
}
```

**Acceptance Criteria**:
- [x] Tracing spans for event publishing
- [x] Trace context injection into events
- [x] Span attributes for event metadata
- [x] Error recording in spans

---

#### Task 5.3: Add Tracing to Event Consumption (0.5 days)

**File**: `internal/shared/infrastructure/events/nats_event_bus_tracing.go` (continued)

**Implementation**:
```go
// SubscribeWithTracing subscribes to events with distributed tracing
func (bus *NATSEventBus) SubscribeWithTracing(eventType string, handler domain.EventHandler) error {
    // Wrap handler to extract and continue trace
    tracedHandler := func(ctx context.Context, event domain.DomainEvent) error {
        // Extract trace context from event
        var traceCtx context.Context
        if traceable, ok := event.(TraceableEvent); ok {
            propagator := otel.GetTextMapPropagator()
            carrier := propagation.MapCarrier(traceable.GetTraceContext())
            traceCtx = propagator.Extract(ctx, carrier)
        } else {
            traceCtx = ctx
        }

        // Start consumption span
        traceCtx, span := tracer.Start(traceCtx, "event.consume",
            oteltrace.WithAttributes(
                attribute.String("event.type", event.GetEventType()),
                attribute.String("event.id", event.GetEventID().String()),
                attribute.String("handler", getHandlerName(handler)),
            ),
        )
        defer span.End()

        // Execute handler
        err := handler(traceCtx, event)
        if err != nil {
            span.RecordError(err)
            span.SetStatus(codes.Error, err.Error())
            return err
        }

        span.SetStatus(codes.Ok, "Event consumed successfully")
        return nil
    }

    return bus.Subscribe(eventType, tracedHandler)
}
```

**Acceptance Criteria**:
- [x] Trace context extraction from events
- [x] Consumption spans linked to publish spans
- [x] Handler execution as child spans
- [x] Complete trace from producer to consumer

---

#### Task 5.4: Add Tracing to Inbox/Outbox Patterns (0.5 days)

**File**: `internal/shared/infrastructure/messaging/inbox/inbox_store_tracing.go` (new)

**Implementation**:
```go
package inbox

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
)

var tracer = otel.Tracer("maagi.inbox")

// ProcessIdempotentWithTracing processes event with tracing
func (s *InboxStore) ProcessIdempotentWithTracing(
    ctx context.Context,
    messageID string,
    handler string,
    processFn func(ctx context.Context) error,
) error {
    ctx, span := tracer.Start(ctx, "inbox.process",
        oteltrace.WithAttributes(
            attribute.String("message.id", messageID),
            attribute.String("handler", handler),
        ),
    )
    defer span.End()

    err := s.ProcessIdempotent(ctx, messageID, handler, processFn)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return err
    }

    span.SetStatus(codes.Ok, "Event processed idempotently")
    return nil
}
```

**Outbox Tracing** (`internal/shared/infrastructure/messaging/outbox/outbox_processor_tracing.go`):
```go
package outbox

import (
    "context"
    "go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("maagi.outbox")

// PublishPendingWithTracing publishes outbox events with tracing
func (p *OutboxProcessor) PublishPendingWithTracing(ctx context.Context) error {
    ctx, span := tracer.Start(ctx, "outbox.publish_pending")
    defer span.End()

    err := p.PublishPending(ctx)
    if err != nil {
        span.RecordError(err)
        return err
    }

    return nil
}
```

**Acceptance Criteria**:
- [x] Inbox pattern spans
- [x] Outbox pattern spans
- [x] Idempotency tracking in traces
- [x] Complete end-to-end trace visibility

---

### Phase 5 Summary

**Deliverables**:
- ✅ OpenTelemetry infrastructure
- ✅ Event publishing tracing
- ✅ Event consumption tracing
- ✅ Inbox/Outbox pattern tracing
- ✅ Jaeger integration

**Files Created**:
- `internal/shared/infrastructure/tracing/tracer.go`
- `internal/shared/infrastructure/events/nats_event_bus_tracing.go`
- `internal/shared/infrastructure/messaging/inbox/inbox_store_tracing.go`
- `internal/shared/infrastructure/messaging/outbox/outbox_processor_tracing.go`

**Files Modified**:
- `internal/shared/domain/event.go` (add TraceableEvent interface)

**Time**: 2-3 days
**Next**: Phase 6 - Module Documentation

---

## Phase 6: Module Documentation

**Goal**: Create comprehensive module-specific event documentation

**Duration**: 1-2 days
**Priority**: Medium (developer experience)

### Documentation Structure

```
docs/events/
├── README.md                           # Overview and getting started
├── event-catalog.md                    # Complete event catalog
├── publishing-guide.md                 # How to publish events
├── consumption-guide.md                # How to consume events
├── modules/
│   ├── property-events.md             # Property module events
│   ├── rental-events.md               # Rental module events
│   ├── financial-events.md            # Financial module events
│   ├── user-events.md                 # User module events
│   └── kpi-events.md                  # KPI module events
└── patterns/
    ├── outbox-pattern.md              # Outbox pattern guide
    ├── inbox-pattern.md               # Inbox pattern guide
    └── distributed-tracing.md         # Tracing guide
```

### Implementation Tasks

#### Task 6.1: Create Event Catalog Documentation (0.5 days)

**File**: `docs/events/event-catalog.md` (new)

**Content**:
```markdown
# MAAGI Event Catalog

Complete catalog of all events in the MAAGI system.

## Property Events

### property.registered

**Category**: property
**Stream**: property-events
**Version**: 1
**Description**: Emitted when a new property is registered in the system

**Payload**:
```json
{
  "property_id": "uuid",
  "title": "string",
  "property_type": "residential|commercial|industrial|land",
  "owner_id": "uuid",
  "address": {
    "street": "string",
    "city": "string",
    "postal_code": "string"
  }
}
```

**Consumers**:
- Financial Module: Creates financial account for property
- KPI Module: Updates property count metrics
- Notification Module: Sends welcome email to owner

**Example**:
```go
event := property.NewPropertyRegisteredEvent(
    propertyID,
    "123 Main St",
    property.TypeResidential,
    ownerID,
)
eventBus.Publish(ctx, event)
```

---

### property.updated
// ... similar documentation for all 100+ events
```

**Acceptance Criteria**:
- [x] All events documented
- [x] Payload schemas with examples
- [x] Consumer list for each event
- [x] Code examples

---

#### Task 6.2: Create Module-Specific Guides (0.5 days)

**File**: `docs/events/modules/property-events.md` (new)

**Content Template**:
```markdown
# Property Module Events

## Overview

The Property module publishes events related to property lifecycle management.

## Events Published

1. **property.registered** - New property added
2. **property.updated** - Property details modified
3. **property.status-changed** - Property status changed
4. **property.characteristics-updated** - Property features updated
5. **property.document-uploaded** - New document added
6. **property.image-added** - New image added
7. **property.ownership-transferred** - Ownership changed

## Events Consumed

1. **user.registered** - Creates owner profile when user registers
2. **financial.payment.completed** - Updates property financial status

## Event Flows

### Property Registration Flow
```
1. User submits property registration form
2. Property.Create() domain method called
3. PropertyRegisteredEvent added to aggregate
4. Event published via outbox pattern
5. Consumers process event:
   - Financial: Create account
   - KPI: Update metrics
   - Notification: Send email
```

## Code Examples

### Publishing Events
```go
// In property aggregate
func (p *Property) Register(...) error {
    // Business logic

    // Add event
    p.AddEvent(NewPropertyRegisteredEvent(p.ID, p.Title, ...))

    return nil
}
```

### Consuming Events
```go
// In financial module
func (h *PropertyFinancialHandler) HandlePropertyRegistered(
    ctx context.Context,
    event PropertyRegisteredEvent,
) error {
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetEventID().String(),
        "PropertyFinancialHandler",
        func(ctx context.Context) error {
            // Create financial account
            return h.financialService.CreatePropertyAccount(...)
        },
    )
}
```

## Testing

// Test examples for module events
```

**Create similar guides for**:
- `rental-events.md`
- `financial-events.md`
- `user-events.md`
- `kpi-events.md`

**Acceptance Criteria**:
- [x] One guide per module
- [x] Event flows documented
- [x] Code examples included
- [x] Testing guidance

---

#### Task 6.3: Create Pattern Guides (0.5 days)

**File**: `docs/events/patterns/inbox-pattern.md` (new)

**Content**:
```markdown
# Inbox Pattern Implementation Guide

## Overview

The inbox pattern ensures exactly-once event processing by tracking processed message IDs in a database table.

## When to Use

Use the inbox pattern for ALL event handlers that:
- Modify database state
- Call external APIs
- Send notifications
- Perform any side effects

## Implementation Steps

### Step 1: Use ProcessIdempotent Wrapper

```go
func (h *MyHandler) HandleMyEvent(ctx context.Context, event MyEvent) error {
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetEventID().String(),  // Unique message ID
        "MyHandler",                   // Handler identifier
        func(ctx context.Context) error {
            // Your business logic here
            return h.service.DoSomething(ctx, event)
        },
    )
}
```

### Step 2: Subscribe to Event

```go
eventBus.Subscribe("my.event.type", handler.HandleMyEvent)
```

## How It Works

1. Event arrives from NATS
2. `ProcessIdempotent` checks if message ID exists in inbox table
3. If exists → Skip processing (already handled)
4. If not exists → Execute handler and record message ID
5. Both checks/inserts happen in same transaction

## Testing

```go
func TestInboxIdempotency(t *testing.T) {
    // Process event first time
    err := handler.HandleMyEvent(ctx, event)
    assert.NoError(t, err)

    // Process same event again
    err = handler.HandleMyEvent(ctx, event)
    assert.NoError(t, err) // Should succeed but not re-process

    // Verify side effect only happened once
    count := getActionCount()
    assert.Equal(t, 1, count)
}
```

## Monitoring

Check inbox metrics:
```bash
curl http://localhost:8080/api/v1/health/inbox
```

## Troubleshooting

### Duplicate Processing Detected
- Check if handler is using ProcessIdempotent
- Verify event ID is stable across retries
- Check transaction boundaries

### Inbox Table Growing Too Large
- Cleanup service runs daily by default
- Default retention: 7 days
- Configure in application.go
```

**Create similar guides for**:
- `outbox-pattern.md`
- `distributed-tracing.md`

**Acceptance Criteria**:
- [x] Step-by-step implementation guides
- [x] Code examples
- [x] Testing guidance
- [x] Troubleshooting tips

---

### Phase 6 Summary

**Deliverables**:
- ✅ Complete event catalog documentation
- ✅ Module-specific event guides
- ✅ Pattern implementation guides
- ✅ Code examples and best practices

**Files Created**:
- `docs/events/README.md`
- `docs/events/event-catalog.md`
- `docs/events/publishing-guide.md`
- `docs/events/consumption-guide.md`
- `docs/events/modules/*.md` (5 files)
- `docs/events/patterns/*.md` (3 files)

**Time**: 1-2 days
**Completion**: All enhancement phases complete

---

## Testing Strategy

### Unit Tests
- EventRegistry operations
- Configuration loader validation
- Metrics recording
- Tracing context propagation

### Integration Tests
- Event catalog API endpoints
- Configuration hot reload
- Metrics collection
- End-to-end tracing

### Performance Tests
- Event publishing throughput with metrics
- Tracing overhead measurement
- Configuration reload impact
- API response times

### Test Coverage Goals
- Unit test coverage: 90%+
- Integration test coverage: 80%+
- All critical paths tested

---

## Migration Plan

### Phase 1-2: Low Risk (EventRegistry + Configuration)
- Deploy with feature flag disabled
- Validate configuration loads correctly
- Enable EventRegistry in non-production
- Monitor for performance impact
- Gradual rollout to production

### Phase 3: Zero Risk (Event Catalog API)
- New endpoints, no existing code changes
- Deploy directly to production
- Monitor API performance

### Phase 4: Low Risk (Prometheus Metrics)
- Metrics collection is additive
- Deploy directly to production
- Import Grafana dashboard
- Set up alerts

### Phase 5-6: Zero Risk (Tracing + Docs)
- Tracing is optional (feature flag)
- Documentation is risk-free
- Deploy when ready

### Rollback Strategy
- All enhancements are backward compatible
- Can disable via feature flags
- No database schema changes
- Can revert to previous version safely

---

## Success Criteria

### Technical Success
- [x] All 100+ events registered in EventRegistry
- [x] Configuration-based stream management working
- [x] Event catalog API operational (100% uptime)
- [x] Prometheus metrics collecting (0 gaps)
- [x] Distributed tracing end-to-end (trace success rate >95%)
- [x] All documentation complete and accurate

### Performance Success
- [x] Event publishing latency increase <5%
- [x] Event consumption latency increase <5%
- [x] API response time <100ms (p95)
- [x] Metrics collection overhead <1% CPU
- [x] Tracing overhead <2% latency

### Operational Success
- [x] Zero production incidents related to enhancements
- [x] Grafana dashboards in use by team
- [x] Event catalog API used by developers
- [x] Distributed tracing aids in 3+ incident investigations
- [x] Configuration changes made without deployment

### Developer Experience Success
- [x] Time to add new event type reduced from 30min to 5min
- [x] Event discovery improved (no source code reading needed)
- [x] Debugging improved with distributed tracing
- [x] Documentation consulted by 100% of team

---

## Timeline Summary

| Phase | Duration | Dependencies | Risk |
|-------|----------|--------------|------|
| Phase 1: EventRegistry | 3-4 days | None | Low |
| Phase 2: Configuration | 2-3 days | Phase 1 | Low |
| Phase 3: Event Catalog API | 2 days | Phase 1 | Low |
| Phase 4: Prometheus Metrics | 2 days | None | Low |
| Phase 5: Distributed Tracing | 2-3 days | None | Low |
| Phase 6: Documentation | 1-2 days | All phases | None |
| **Total** | **12-16 days** | **2-3 weeks** | **Low** |

---

## Conclusion

This enhancement plan builds upon the solid foundation of the completed inbox pattern implementation to add powerful new capabilities:

1. **EventRegistry** enables dynamic event management without code changes
2. **Configuration-based streams** simplifies event system maintenance
3. **Event Catalog API** provides runtime event discovery
4. **Prometheus Metrics** delivers comprehensive observability
5. **Distributed Tracing** enables end-to-end event flow visibility
6. **Module Documentation** improves developer experience

All enhancements are:
- ✅ **Independent** - Can be implemented in any order
- ✅ **Backward Compatible** - No breaking changes
- ✅ **Low Risk** - Feature flags and rollback capability
- ✅ **High Value** - Measurable improvements to operations and development

**Recommended Approach**: Implement phases 1-4 first (highest value), then phases 5-6 as time permits.

---

**Document Version**: 1.0
**Date**: 2025-11-12
**Status**: Complete - Ready for Review
**Next Steps**: Team review and timeline approval
