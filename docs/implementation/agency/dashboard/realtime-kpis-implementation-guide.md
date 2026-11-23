# Realtime Dashboard KPIs - Implementation Guide

**Status**: In Progress
**Created**: 2025-03-11
**Last Updated**: 2025-03-11
**Related Proposal**: [Realtime Dashboard KPIs Proposal](../../../proposals/agency-portal/realtime-dashboard-kpis-proposal.md)

## Table of Contents
1. [Overview](#overview)
2. [Architecture Review](#architecture-review)
3. [Phase 1: Foundation](#phase-1-foundation-week-1-2)
4. [Phase 2: Core KPIs](#phase-2-core-kpis-week-3-4)
5. [Phase 3: Financial KPIs](#phase-3-financial-kpis-week-5)
6. [Phase 4: Enhanced UX](#phase-4-enhanced-ux-week-6-7)
7. [Phase 5: Performance & Polish](#phase-5-performance--polish-week-8)
8. [Testing Strategy](#testing-strategy)
9. [Deployment Plan](#deployment-plan)
10. [Troubleshooting Guide](#troubleshooting-guide)

---

## Overview

This guide provides detailed implementation instructions for adding realtime KPI updates to the Agency Dashboard. The implementation leverages the existing WebSocket infrastructure used for bulk import notifications and extends it to support dashboard metrics.

**Key Deliverables:**
- Backend KPI event system
- Frontend realtime composable
- 5 realtime KPIs (Owner, Property, Renter, Maintenance, Revenue)
- Visual change indicators
- Comprehensive test coverage

**Technology Stack:**
- **Backend**: Go 1.21+, NATS JetStream, GORM, PostgreSQL
- **Frontend**: Vue 3, TypeScript, WebSocket API
- **Testing**: Go testing, Vitest, Playwright

---

## Architecture Review

### Existing Infrastructure

**WebSocket Hub** (`internal/modules/realtime/hub/websocket_hub.go`):
- Singleton WebSocket server
- NATS JetStream integration
- Topic-based message routing
- Connection lifecycle management
- Multi-tenant support

**Frontend WebSocket** (`frontend/maagi-ui/src/composables/useBulkImportRealtime.ts`):
- Singleton WebSocket connection
- Automatic reconnection with exponential backoff
- Topic subscription system
- Event normalization
- Multi-listener support

### New Components

**Backend:**
- Domain events for KPI changes (`internal/shared/domain/kpi_events.go`)
- KPI tracking service (`internal/modules/reporting/application/services/kpi_tracker_service.go`)
- NATS topic configuration updates
- Integration hooks in Owner, Property, Lease, Financial modules

**Frontend:**
- Dashboard realtime composable (`frontend/maagi-ui/src/composables/useDashboardRealtime.ts`)
- Enhanced DashboardView component
- Visual change indicators
- Connection status UI

---

## Phase 1: Foundation (Week 1-2)

### 1.1 Backend: KPI Domain Events

**File**: `internal/shared/domain/kpi_events.go`

```go
package domain

import (
    "time"
)

// KPI Event Types
const (
    EventKPIOwnerCountChanged        = "kpi.owner.count_changed"
    EventKPIPropertyCountChanged     = "kpi.property.count_changed"
    EventKPIRenterCountChanged       = "kpi.renter.count_changed"
    EventKPIMaintenanceCountChanged  = "kpi.maintenance.count_changed"
    EventKPIRevenueChanged           = "kpi.revenue.changed"
)

// BaseKPIEvent contains common fields for all KPI events
type BaseKPIEvent struct {
    BaseEvent
    TenantID     ID        `json:"tenant_id"`
    ChangeReason string    `json:"change_reason"`
    Timestamp    time.Time `json:"timestamp"`
}

// OwnerCountChangedEvent represents a change in owner count
type OwnerCountChangedEvent struct {
    BaseKPIEvent
    OldCount        int `json:"old_count"`
    NewCount        int `json:"new_count"`
    PropertiesCount int `json:"properties_count"`
}

func NewOwnerCountChangedEvent(tenantID ID, oldCount, newCount, propertiesCount int, reason string) OwnerCountChangedEvent {
    return OwnerCountChangedEvent{
        BaseKPIEvent: BaseKPIEvent{
            BaseEvent:    NewBaseEvent(EventKPIOwnerCountChanged),
            TenantID:     tenantID,
            ChangeReason: reason,
            Timestamp:    time.Now(),
        },
        OldCount:        oldCount,
        NewCount:        newCount,
        PropertiesCount: propertiesCount,
    }
}

// PropertyCountChangedEvent represents a change in property count
type PropertyCountChangedEvent struct {
    BaseKPIEvent
    OldCount int  `json:"old_count"`
    NewCount int  `json:"new_count"`
    OwnerID  *ID  `json:"owner_id,omitempty"`
}

func NewPropertyCountChangedEvent(tenantID ID, oldCount, newCount int, ownerID *ID, reason string) PropertyCountChangedEvent {
    return PropertyCountChangedEvent{
        BaseKPIEvent: BaseKPIEvent{
            BaseEvent:    NewBaseEvent(EventKPIPropertyCountChanged),
            TenantID:     tenantID,
            ChangeReason: reason,
            Timestamp:    time.Now(),
        },
        OldCount: oldCount,
        NewCount: newCount,
        OwnerID:  ownerID,
    }
}

// RenterCountChangedEvent represents a change in active renter count
type RenterCountChangedEvent struct {
    BaseKPIEvent
    OldCount   int  `json:"old_count"`
    NewCount   int  `json:"new_count"`
    PropertyID *ID  `json:"property_id,omitempty"`
}

func NewRenterCountChangedEvent(tenantID ID, oldCount, newCount int, propertyID *ID, reason string) RenterCountChangedEvent {
    return RenterCountChangedEvent{
        BaseKPIEvent: BaseKPIEvent{
            BaseEvent:    NewBaseEvent(EventKPIRenterCountChanged),
            TenantID:     tenantID,
            ChangeReason: reason,
            Timestamp:    time.Now(),
        },
        OldCount:   oldCount,
        NewCount:   newCount,
        PropertyID: propertyID,
    }
}

// MaintenanceCountChangedEvent represents a change in maintenance requests
type MaintenanceCountChangedEvent struct {
    BaseKPIEvent
    OldCount int    `json:"old_count"`
    NewCount int    `json:"new_count"`
    Status   string `json:"status"` // "pending", "in_progress", "completed"
}

func NewMaintenanceCountChangedEvent(tenantID ID, oldCount, newCount int, status, reason string) MaintenanceCountChangedEvent {
    return MaintenanceCountChangedEvent{
        BaseKPIEvent: BaseKPIEvent{
            BaseEvent:    NewBaseEvent(EventKPIMaintenanceCountChanged),
            TenantID:     tenantID,
            ChangeReason: reason,
            Timestamp:    time.Now(),
        },
        OldCount: oldCount,
        NewCount: newCount,
        Status:   status,
    }
}

// RevenueChangedEvent represents a change in monthly revenue
type RevenueChangedEvent struct {
    BaseKPIEvent
    OldRevenue Money  `json:"old_revenue"`
    NewRevenue Money  `json:"new_revenue"`
    Month      string `json:"month"` // "2025-03"
    InvoiceID  *ID    `json:"invoice_id,omitempty"`
}

func NewRevenueChangedEvent(tenantID ID, oldRevenue, newRevenue Money, month string, invoiceID *ID, reason string) RevenueChangedEvent {
    return RevenueChangedEvent{
        BaseKPIEvent: BaseKPIEvent{
            BaseEvent:    NewBaseEvent(EventKPIRevenueChanged),
            TenantID:     tenantID,
            ChangeReason: reason,
            Timestamp:    time.Now(),
        },
        OldRevenue: oldRevenue,
        NewRevenue: newRevenue,
        Month:      month,
        InvoiceID:  invoiceID,
    }
}
```

**Testing Requirements:**
- Unit tests for event construction
- JSON marshaling/unmarshaling tests
- Validation for required fields

**Test File**: `internal/shared/domain/kpi_events_test.go`

```go
package domain

import (
    "encoding/json"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestOwnerCountChangedEvent(t *testing.T) {
    tenantID := IDFromUUID(uuid.New())

    event := NewOwnerCountChangedEvent(tenantID, 5, 6, 15, "created")

    assert.Equal(t, EventKPIOwnerCountChanged, event.EventType())
    assert.Equal(t, tenantID, event.TenantID)
    assert.Equal(t, 5, event.OldCount)
    assert.Equal(t, 6, event.NewCount)
    assert.Equal(t, 15, event.PropertiesCount)
    assert.Equal(t, "created", event.ChangeReason)
    assert.WithinDuration(t, time.Now(), event.Timestamp, time.Second)
}

func TestOwnerCountChangedEvent_JSONMarshaling(t *testing.T) {
    tenantID := IDFromUUID(uuid.New())
    event := NewOwnerCountChangedEvent(tenantID, 5, 6, 15, "created")

    // Marshal to JSON
    data, err := json.Marshal(event)
    require.NoError(t, err)

    // Unmarshal back
    var unmarshaled OwnerCountChangedEvent
    err = json.Unmarshal(data, &unmarshaled)
    require.NoError(t, err)

    assert.Equal(t, event.TenantID, unmarshaled.TenantID)
    assert.Equal(t, event.OldCount, unmarshaled.OldCount)
    assert.Equal(t, event.NewCount, unmarshaled.NewCount)
    assert.Equal(t, event.PropertiesCount, unmarshaled.PropertiesCount)
}

// Similar tests for other event types...
```

---

### 1.2 Backend: KPI Tracker Service

**File**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

```go
package services

import (
    "context"
    "fmt"
    "time"

    "gorm.io/gorm"

    "maagi/internal/shared/domain"
    "maagi/internal/shared/events"
    ownerDomain "maagi/internal/modules/owner/domain"
    propertyDomain "maagi/internal/modules/property/domain"
    leaseDomain "maagi/internal/modules/rental/domain"
)

// CacheInterface defines methods for caching KPI values
type CacheInterface interface {
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    GetInt(ctx context.Context, key string) int
}

// KPITrackerService tracks changes in dashboard KPIs and publishes events
type KPITrackerService struct {
    db       *gorm.DB
    eventBus events.EventBus
    cache    CacheInterface
    logger   domain.Logger
}

// NewKPITrackerService creates a new KPI tracker service
func NewKPITrackerService(
    db *gorm.DB,
    eventBus events.EventBus,
    cache CacheInterface,
    logger domain.Logger,
) *KPITrackerService {
    return &KPITrackerService{
        db:       db,
        eventBus: eventBus,
        cache:    cache,
        logger:   logger,
    }
}

// TrackOwnerCount monitors owner count changes and publishes events
func (s *KPITrackerService) TrackOwnerCount(ctx context.Context, tenantID domain.ID, changeReason string) error {
    cacheKey := fmt.Sprintf("kpi:owners:%s", tenantID.String())

    // Get cached count
    oldCount := s.cache.GetInt(ctx, cacheKey)

    // Query current count from database
    var newCount int64
    err := s.db.WithContext(ctx).
        Model(&ownerDomain.Owner{}).
        Where("tenant_id = ? AND deleted_at IS NULL", tenantID.UUID()).
        Count(&newCount).Error
    if err != nil {
        s.logger.Error("Failed to count owners", "error", err, "tenant_id", tenantID)
        return fmt.Errorf("failed to count owners: %w", err)
    }

    // Get properties count for this tenant
    var propertiesCount int64
    err = s.db.WithContext(ctx).
        Model(&propertyDomain.Property{}).
        Joins("JOIN user_management.owners ON property_management.properties.owner_id = owners.id").
        Where("owners.tenant_id = ? AND owners.deleted_at IS NULL", tenantID.UUID()).
        Count(&propertiesCount).Error
    if err != nil {
        s.logger.Warn("Failed to count properties", "error", err, "tenant_id", tenantID)
        propertiesCount = 0 // Continue with 0 if count fails
    }

    // Only publish event if count changed
    if int(newCount) != oldCount {
        event := domain.NewOwnerCountChangedEvent(
            tenantID,
            oldCount,
            int(newCount),
            int(propertiesCount),
            changeReason,
        )

        s.logger.Info("Publishing owner count change event",
            "tenant_id", tenantID,
            "old_count", oldCount,
            "new_count", newCount,
            "reason", changeReason)

        if err := s.eventBus.Publish(ctx, domain.EventKPIOwnerCountChanged, event); err != nil {
            s.logger.Error("Failed to publish owner count event", "error", err)
            return fmt.Errorf("failed to publish event: %w", err)
        }

        // Update cache with new count
        if err := s.cache.Set(ctx, cacheKey, int(newCount), 0); err != nil {
            s.logger.Warn("Failed to update cache", "error", err)
        }
    }

    return nil
}

// TrackPropertyCount monitors property count changes and publishes events
func (s *KPITrackerService) TrackPropertyCount(ctx context.Context, tenantID domain.ID, ownerID *domain.ID, changeReason string) error {
    cacheKey := fmt.Sprintf("kpi:properties:%s", tenantID.String())

    oldCount := s.cache.GetInt(ctx, cacheKey)

    var newCount int64
    query := s.db.WithContext(ctx).Model(&propertyDomain.Property{})

    if ownerID != nil {
        // Count properties for specific owner
        query = query.Where("owner_id = ? AND deleted_at IS NULL", ownerID.UUID())
    } else {
        // Count all properties for tenant
        query = query.
            Joins("JOIN user_management.owners ON property_management.properties.owner_id = owners.id").
            Where("owners.tenant_id = ? AND property_management.properties.deleted_at IS NULL", tenantID.UUID())
    }

    err := query.Count(&newCount).Error
    if err != nil {
        s.logger.Error("Failed to count properties", "error", err, "tenant_id", tenantID)
        return fmt.Errorf("failed to count properties: %w", err)
    }

    if int(newCount) != oldCount {
        event := domain.NewPropertyCountChangedEvent(
            tenantID,
            oldCount,
            int(newCount),
            ownerID,
            changeReason,
        )

        s.logger.Info("Publishing property count change event",
            "tenant_id", tenantID,
            "old_count", oldCount,
            "new_count", newCount,
            "reason", changeReason)

        if err := s.eventBus.Publish(ctx, domain.EventKPIPropertyCountChanged, event); err != nil {
            s.logger.Error("Failed to publish property count event", "error", err)
            return fmt.Errorf("failed to publish event: %w", err)
        }

        if err := s.cache.Set(ctx, cacheKey, int(newCount), 0); err != nil {
            s.logger.Warn("Failed to update cache", "error", err)
        }
    }

    return nil
}

// TrackRenterCount monitors active renter count changes
func (s *KPITrackerService) TrackRenterCount(ctx context.Context, tenantID domain.ID, propertyID *domain.ID, changeReason string) error {
    cacheKey := fmt.Sprintf("kpi:renters:%s", tenantID.String())

    oldCount := s.cache.GetInt(ctx, cacheKey)

    // Count active leases (renters)
    var newCount int64
    query := s.db.WithContext(ctx).
        Model(&leaseDomain.Lease{}).
        Where("status = ? AND deleted_at IS NULL", "active")

    if propertyID != nil {
        query = query.Where("property_id = ?", propertyID.UUID())
    } else {
        // Join with properties and owners to filter by tenant
        query = query.
            Joins("JOIN property_management.properties ON rental_management.leases.property_id = properties.id").
            Joins("JOIN user_management.owners ON properties.owner_id = owners.id").
            Where("owners.tenant_id = ?", tenantID.UUID())
    }

    err := query.Count(&newCount).Error
    if err != nil {
        s.logger.Error("Failed to count renters", "error", err, "tenant_id", tenantID)
        return fmt.Errorf("failed to count renters: %w", err)
    }

    if int(newCount) != oldCount {
        event := domain.NewRenterCountChangedEvent(
            tenantID,
            oldCount,
            int(newCount),
            propertyID,
            changeReason,
        )

        s.logger.Info("Publishing renter count change event",
            "tenant_id", tenantID,
            "old_count", oldCount,
            "new_count", newCount,
            "reason", changeReason)

        if err := s.eventBus.Publish(ctx, domain.EventKPIRenterCountChanged, event); err != nil {
            s.logger.Error("Failed to publish renter count event", "error", err)
            return fmt.Errorf("failed to publish event: %w", err)
        }

        if err := s.cache.Set(ctx, cacheKey, int(newCount), 0); err != nil {
            s.logger.Warn("Failed to update cache", "error", err)
        }
    }

    return nil
}

// TrackMaintenanceCount monitors maintenance request count changes
func (s *KPITrackerService) TrackMaintenanceCount(ctx context.Context, tenantID domain.ID, status, changeReason string) error {
    cacheKey := fmt.Sprintf("kpi:maintenance:%s:%s", tenantID.String(), status)

    oldCount := s.cache.GetInt(ctx, cacheKey)

    var newCount int64
    err := s.db.WithContext(ctx).
        Table("maintenance_management.maintenance_requests").
        Joins("JOIN property_management.properties ON maintenance_requests.property_id = properties.id").
        Joins("JOIN user_management.owners ON properties.owner_id = owners.id").
        Where("owners.tenant_id = ? AND maintenance_requests.status = ? AND maintenance_requests.deleted_at IS NULL", tenantID.UUID(), status).
        Count(&newCount).Error
    if err != nil {
        s.logger.Error("Failed to count maintenance requests", "error", err, "tenant_id", tenantID, "status", status)
        return fmt.Errorf("failed to count maintenance requests: %w", err)
    }

    if int(newCount) != oldCount {
        event := domain.NewMaintenanceCountChangedEvent(
            tenantID,
            oldCount,
            int(newCount),
            status,
            changeReason,
        )

        s.logger.Info("Publishing maintenance count change event",
            "tenant_id", tenantID,
            "status", status,
            "old_count", oldCount,
            "new_count", newCount,
            "reason", changeReason)

        if err := s.eventBus.Publish(ctx, domain.EventKPIMaintenanceCountChanged, event); err != nil {
            s.logger.Error("Failed to publish maintenance count event", "error", err)
            return fmt.Errorf("failed to publish event: %w", err)
        }

        if err := s.cache.Set(ctx, cacheKey, int(newCount), 0); err != nil {
            s.logger.Warn("Failed to update cache", "error", err)
        }
    }

    return nil
}

// TrackRevenue monitors monthly revenue changes
func (s *KPITrackerService) TrackRevenue(ctx context.Context, tenantID domain.ID, month string, invoiceID *domain.ID, changeReason string) error {
    cacheKey := fmt.Sprintf("kpi:revenue:%s:%s", tenantID.String(), month)

    // Get old revenue from cache (stored as cents)
    oldRevenueCents := s.cache.GetInt(ctx, cacheKey)
    oldRevenue := domain.Money{Amount: int64(oldRevenueCents), Currency: "XOF"}

    // Calculate current monthly revenue
    var totalRevenue struct {
        Amount   int64
        Currency string
    }

    err := s.db.WithContext(ctx).
        Table("financial_management.invoices").
        Select("COALESCE(SUM((amount->>'amount')::bigint), 0) as amount, 'XOF' as currency").
        Joins("JOIN user_management.owners ON invoices.owner_id = owners.id").
        Where("owners.tenant_id = ? AND DATE_TRUNC('month', invoices.due_date) = ? AND invoices.deleted_at IS NULL",
            tenantID.UUID(), month+"-01").
        Scan(&totalRevenue).Error
    if err != nil {
        s.logger.Error("Failed to calculate revenue", "error", err, "tenant_id", tenantID, "month", month)
        return fmt.Errorf("failed to calculate revenue: %w", err)
    }

    newRevenue := domain.Money{Amount: totalRevenue.Amount, Currency: totalRevenue.Currency}

    if newRevenue.Amount != oldRevenue.Amount {
        event := domain.NewRevenueChangedEvent(
            tenantID,
            oldRevenue,
            newRevenue,
            month,
            invoiceID,
            changeReason,
        )

        s.logger.Info("Publishing revenue change event",
            "tenant_id", tenantID,
            "month", month,
            "old_revenue", oldRevenue.Amount,
            "new_revenue", newRevenue.Amount,
            "reason", changeReason)

        if err := s.eventBus.Publish(ctx, domain.EventKPIRevenueChanged, event); err != nil {
            s.logger.Error("Failed to publish revenue event", "error", err)
            return fmt.Errorf("failed to publish event: %w", err)
        }

        if err := s.cache.Set(ctx, cacheKey, int(newRevenue.Amount), 0); err != nil {
            s.logger.Warn("Failed to update cache", "error", err)
        }
    }

    return nil
}
```

**Testing Requirements:**

**Test File**: `internal/modules/reporting/application/services/kpi_tracker_service_test.go`

```go
package services

import (
    "context"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "gorm.io/gorm"

    "maagi/internal/shared/domain"
)

// MockCache is a mock implementation of CacheInterface
type MockCache struct {
    mock.Mock
}

func (m *MockCache) Get(ctx context.Context, key string) (interface{}, error) {
    args := m.Called(ctx, key)
    return args.Get(0), args.Error(1)
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    args := m.Called(ctx, key, value, ttl)
    return args.Error(0)
}

func (m *MockCache) GetInt(ctx context.Context, key string) int {
    args := m.Called(ctx, key)
    return args.Int(0)
}

// MockEventBus is a mock implementation of EventBus
type MockEventBus struct {
    mock.Mock
    PublishedEvents []interface{}
}

func (m *MockEventBus) Publish(ctx context.Context, topic string, event interface{}) error {
    m.PublishedEvents = append(m.PublishedEvents, event)
    args := m.Called(ctx, topic, event)
    return args.Error(0)
}

func TestKPITrackerService_TrackOwnerCount(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    mockCache := new(MockCache)
    mockEventBus := new(MockEventBus)
    logger := &testLogger{}

    service := NewKPITrackerService(db, mockEventBus, mockCache, logger)

    tenantID := domain.IDFromUUID(uuid.New())

    // Mock cache returning old count of 5
    mockCache.On("GetInt", mock.Anything, mock.Anything).Return(5)
    mockCache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
    mockEventBus.On("Publish", mock.Anything, domain.EventKPIOwnerCountChanged, mock.Anything).Return(nil)

    // Create test owners
    createTestOwners(t, db, tenantID, 6)

    // Execute
    err := service.TrackOwnerCount(context.Background(), tenantID, "created")

    // Assert
    assert.NoError(t, err)
    mockEventBus.AssertCalled(t, "Publish", mock.Anything, domain.EventKPIOwnerCountChanged, mock.Anything)

    // Verify published event
    assert.Len(t, mockEventBus.PublishedEvents, 1)
    event := mockEventBus.PublishedEvents[0].(domain.OwnerCountChangedEvent)
    assert.Equal(t, 5, event.OldCount)
    assert.Equal(t, 6, event.NewCount)
}

// Helper functions for test setup
func setupTestDB(t *testing.T) *gorm.DB {
    // Setup test database connection
    // ...implementation
    return nil
}

func createTestOwners(t *testing.T, db *gorm.DB, tenantID domain.ID, count int) {
    // Create test owners
    // ...implementation
}
```

---

### 1.3 Backend: NATS Topic Configuration

**File**: `internal/modules/realtime/hub/topics.go` (update existing)

```go
package hub

const (
    // Existing topics
    TopicImportJobStatusChanged = "import.job.status_changed"
    TopicImportJobCompleted     = "import.job.completed"

    // KPI Topics (NEW)
    TopicKPIOwnerCount      = "kpi.owner.count_changed"
    TopicKPIPropertyCount   = "kpi.property.count_changed"
    TopicKPIRenterCount     = "kpi.renter.count_changed"
    TopicKPIMaintenance     = "kpi.maintenance.count_changed"
    TopicKPIRevenue         = "kpi.revenue.changed"

    // Wildcard for all KPI events
    TopicKPIAll = "kpi.>"
)

// GetKPITopics returns all KPI topic patterns
func GetKPITopics() []string {
    return []string{
        TopicKPIOwnerCount,
        TopicKPIPropertyCount,
        TopicKPIRenterCount,
        TopicKPIMaintenance,
        TopicKPIRevenue,
    }
}
```

**File**: `internal/modules/realtime/hub/websocket_hub.go` (update existing)

```go
// Add to WebSocketHub initialization
func (h *WebSocketHub) setupKPISubscriptions() error {
    for _, topic := range GetKPITopics() {
        if _, err := h.natsConn.Subscribe(topic, h.handleKPIMessage); err != nil {
            return fmt.Errorf("failed to subscribe to %s: %w", topic, err)
        }
        h.logger.Info("Subscribed to KPI topic", "topic", topic)
    }
    return nil
}

func (h *WebSocketHub) handleKPIMessage(msg *nats.Msg) {
    h.logger.Debug("Received KPI message", "subject", msg.Subject)

    // Parse message and route to appropriate clients
    // Filter by tenant_id to ensure proper isolation
    h.broadcastToTenant(msg.Subject, msg.Data)
}
```

---

### 1.4 Frontend: Dashboard Realtime Composable

**File**: `frontend/maagi-ui/src/composables/useDashboardRealtime.ts`

```typescript
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'

interface KPIUpdateEvent {
  kpi_type: 'owner' | 'property' | 'renter' | 'maintenance' | 'revenue'
  tenant_id: string
  old_count?: number
  new_count?: number
  old_revenue?: { amount: number; currency: string }
  new_revenue?: { amount: number; currency: string }
  properties_count?: number
  change_reason: string
  timestamp: number
}

interface WebSocketMessage {
  id: string
  type: 'event' | 'subscribe' | 'unsubscribe'
  topic: string
  timestamp: number
  data: KPIUpdateEvent
  metadata: {
    source: string
    priority: string
  }
}

// Singleton WebSocket connection
let ws: WebSocket | null = null
let isConnected = ref(false)
let reconnectAttempts = ref(0)
const maxReconnectAttempts = 5
const reconnectDelay = 3000

// KPI state
const kpiState = ref({
  ownerCount: 0,
  propertyCount: 0,
  renterCount: 0,
  maintenanceCount: 0,
  monthlyRevenue: 0
})

// Listeners for KPI changes
const listeners = new Map<string, Set<(update: KPIUpdateEvent) => void>>()

/**
 * Composable for realtime dashboard KPI updates via WebSocket
 */
export function useDashboardRealtime() {
  const authStore = useAuthStore()

  /**
   * Subscribe to KPI topics after WebSocket connection
   */
  const subscribeToKPITopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[DashboardRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'kpi.>',  // Subscribe to all KPI events using wildcard
    ]

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
      }

      ws.send(JSON.stringify(subscribeMessage))
      console.log(`[DashboardRealtime] ✅ Subscribed to topic: ${topic}`)
    })
  }

  /**
   * Connect to WebSocket server
   */
  const connect = () => {
    const token = authStore.token
    if (!token) {
      console.warn('[DashboardRealtime] No auth token available')
      return
    }

    if (ws) {
      console.log('[DashboardRealtime] WebSocket already connected')
      return
    }

    const isDevelopment = import.meta.env.DEV
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

    let wsUrl: string
    if (isDevelopment) {
      wsUrl = `ws://localhost:8080/ws?token=${encodeURIComponent(token)}`
    } else {
      wsUrl = `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`
    }

    console.log('[DashboardRealtime] Connecting to WebSocket')

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log('✅ [DashboardRealtime] WebSocket connected')
        isConnected.value = true
        reconnectAttempts.value = 0
        subscribeToKPITopics()
      }

      ws.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data)

          // Filter for KPI events
          if (message.type === 'event' && message.topic.startsWith('kpi.')) {
            console.log('✅ [DashboardRealtime] Received KPI update:', message)
            handleKPIUpdate(message.data)
          }
        } catch (error) {
          console.error('[DashboardRealtime] Error parsing message:', error)
        }
      }

      ws.onerror = (error) => {
        console.error('❌ [DashboardRealtime] WebSocket error:', error)
      }

      ws.onclose = (event) => {
        console.log('⚠️  [DashboardRealtime] WebSocket disconnected')
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          console.log(`[DashboardRealtime] Reconnecting... (${reconnectAttempts.value}/${maxReconnectAttempts})`)
          setTimeout(connect, reconnectDelay)
        }
      }
    } catch (error) {
      console.error('[DashboardRealtime] Failed to create WebSocket:', error)
    }
  }

  /**
   * Disconnect from WebSocket server
   */
  const disconnect = () => {
    if (ws) {
      ws.close()
      ws = null
    }
    isConnected.value = false
  }

  /**
   * Handle incoming KPI update
   */
  const handleKPIUpdate = (update: KPIUpdateEvent) => {
    console.log('[DashboardRealtime] Processing KPI update:', update)

    // Update state based on KPI type
    switch (update.kpi_type) {
      case 'owner':
        if (update.new_count !== undefined) {
          kpiState.value.ownerCount = update.new_count
          if (update.properties_count !== undefined) {
            kpiState.value.propertyCount = update.properties_count
          }
        }
        break

      case 'property':
        if (update.new_count !== undefined) {
          kpiState.value.propertyCount = update.new_count
        }
        break

      case 'renter':
        if (update.new_count !== undefined) {
          kpiState.value.renterCount = update.new_count
        }
        break

      case 'maintenance':
        if (update.new_count !== undefined) {
          kpiState.value.maintenanceCount = update.new_count
        }
        break

      case 'revenue':
        if (update.new_revenue) {
          kpiState.value.monthlyRevenue = update.new_revenue.amount
        }
        break
    }

    // Notify listeners
    const kpiListeners = listeners.get(update.kpi_type)
    if (kpiListeners) {
      kpiListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtime] Error in listener callback:', error)
        }
      })
    }

    // Notify global listeners
    const globalListeners = listeners.get('*')
    if (globalListeners) {
      globalListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtime] Error in global listener:', error)
        }
      })
    }
  }

  /**
   * Subscribe to KPI updates
   * @param kpiType - KPI type to listen for, or '*' for all
   * @param callback - Function to call when updates are received
   * @returns Unsubscribe function
   */
  const subscribe = (kpiType: string, callback: (update: KPIUpdateEvent) => void) => {
    if (!listeners.has(kpiType)) {
      listeners.set(kpiType, new Set())
    }
    listeners.get(kpiType)!.add(callback)

    return () => {
      const callbacks = listeners.get(kpiType)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          listeners.delete(kpiType)
        }
      }
    }
  }

  return {
    // Connection state
    isConnected: computed(() => isConnected.value),
    reconnectAttempts: computed(() => reconnectAttempts.value),

    // Methods
    connect,
    disconnect,
    subscribe,

    // Reactive KPI state
    kpiState: computed(() => kpiState.value)
  }
}

export type { KPIUpdateEvent, WebSocketMessage }
```

**Testing Requirements:**

**Test File**: `frontend/maagi-ui/src/composables/__tests__/useDashboardRealtime.spec.ts`

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { useDashboardRealtime } from '../useDashboardRealtime'

describe('useDashboardRealtime', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('should initialize with default state', () => {
    const { isConnected, kpiState } = useDashboardRealtime()

    expect(isConnected.value).toBe(false)
    expect(kpiState.value.ownerCount).toBe(0)
    expect(kpiState.value.propertyCount).toBe(0)
  })

  it('should update owner count on event', () => {
    const { subscribe, kpiState } = useDashboardRealtime()

    const mockUpdate = {
      kpi_type: 'owner' as const,
      tenant_id: 'test-tenant',
      new_count: 10,
      old_count: 5,
      properties_count: 25,
      change_reason: 'created',
      timestamp: Date.now()
    }

    // Subscribe and trigger update
    const unsubscribe = subscribe('owner', (update) => {
      expect(update.new_count).toBe(10)
    })

    // Manually trigger handleKPIUpdate (in real scenario this comes from WebSocket)
    // You'll need to expose handleKPIUpdate for testing or use integration tests

    unsubscribe()
  })

  // Add more tests for other KPI types, subscription management, etc.
})
```

---

## Phase 2: Core KPIs (Week 3-4)

### 2.1 Owner Module Integration

**File**: `internal/modules/owner/application/services/owner_service.go` (update existing)

```go
type OwnerService struct {
    repo        domain.OwnerRepository
    eventBus    events.EventBus
    kpiTracker  *reportingServices.KPITrackerService // NEW
    logger      domain.Logger
}

func NewOwnerService(
    repo domain.OwnerRepository,
    eventBus events.EventBus,
    kpiTracker *reportingServices.KPITrackerService,
    logger domain.Logger,
) *OwnerService {
    return &OwnerService{
        repo:       repo,
        eventBus:   eventBus,
        kpiTracker: kpiTracker,
        logger:     logger,
    }
}

func (s *OwnerService) CreateOwner(ctx context.Context, cmd CreateOwnerCommand) (*domain.Owner, error) {
    // ... existing validation and creation logic ...

    owner, err := s.repo.Create(ctx, owner)
    if err != nil {
        return nil, fmt.Errorf("failed to create owner: %w", err)
    }

    // Publish domain event
    s.eventBus.Publish(ctx, "owner.created", owner)

    // Track KPI change asynchronously
    go func() {
        if err := s.kpiTracker.TrackOwnerCount(context.Background(), owner.TenantID, "created"); err != nil {
            s.logger.Error("Failed to track owner count", "error", err)
        }
    }()

    return owner, nil
}

func (s *OwnerService) DeleteOwner(ctx context.Context, ownerID domain.ID) error {
    owner, err := s.repo.FindByID(ctx, ownerID)
    if err != nil {
        return err
    }

    if err := s.repo.Delete(ctx, ownerID); err != nil {
        return fmt.Errorf("failed to delete owner: %w", err)
    }

    // Track KPI change
    go func() {
        if err := s.kpiTracker.TrackOwnerCount(context.Background(), owner.TenantID, "deleted"); err != nil {
            s.logger.Error("Failed to track owner count", "error", err)
        }
    }()

    return nil
}
```

**Bootstrap Update**: `cmd/api/bootstrap/modules/owner.go`

```go
func (m *OwnerModule) Startup(ctx context.Context, app *bootstrap.Application) error {
    // ... existing setup ...

    // Get KPI tracker from reporting module
    kpiTracker := app.Services.Get("kpi_tracker").(*reportingServices.KPITrackerService)

    ownerService := ownerServices.NewOwnerService(
        ownerRepo,
        app.EventSystem,
        kpiTracker, // NEW
        app.Logger,
    )

    // ... rest of initialization ...
}
```

### 2.2 Property Module Integration

**File**: `internal/modules/property/application/services/property_service.go` (update existing)

Similar pattern as Owner module:
- Add kpiTracker dependency
- Call TrackPropertyCount in Create, Delete, UpdateOwner methods
- Use goroutines for async tracking

### 2.3 Lease Module Integration

**File**: `internal/modules/rental/application/services/lease_service.go` (update existing)

```go
func (s *LeaseService) CreateLease(ctx context.Context, cmd CreateLeaseCommand) (*domain.Lease, error) {
    // ... existing creation logic ...

    lease, err := s.repo.Create(ctx, lease)
    if err != nil {
        return nil, err
    }

    // Track renter count if lease is active
    if lease.Status == "active" {
        go func() {
            if err := s.kpiTracker.TrackRenterCount(context.Background(), lease.TenantID, &lease.PropertyID, "lease_created"); err != nil {
                s.logger.Error("Failed to track renter count", "error", err)
            }
        }()
    }

    return lease, nil
}

func (s *LeaseService) UpdateLeaseStatus(ctx context.Context, leaseID domain.ID, newStatus string) error {
    // ... update logic ...

    // Track renter count on status change
    go func() {
        reason := fmt.Sprintf("lease_status_changed_to_%s", newStatus)
        if err := s.kpiTracker.TrackRenterCount(context.Background(), lease.TenantID, &lease.PropertyID, reason); err != nil {
            s.logger.Error("Failed to track renter count", "error", err)
        }
    }()

    return nil
}
```

### 2.4 Frontend Dashboard Integration

**File**: `frontend/maagi-ui/src/features/dashboard/views/DashboardView.vue` (update existing)

```vue
<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useDashboardRealtime } from '@/composables/useDashboardRealtime'
import { useToast } from '@/composables/useToast'
import type { KPIUpdateEvent } from '@/composables/useDashboardRealtime'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'
import { usePropertyStore } from '@/stores/property'

// ... existing imports

const authStore = useAuthStore()
const ownerStore = useOwnerStore()
const propertyStore = usePropertyStore()
const toast = useToast()

// Initialize realtime connection
const { connect, disconnect, subscribe, isConnected, kpiState } = useDashboardRealtime()

// Reactive KPI values from WebSocket
const realtimeOwnerCount = computed(() => kpiState.value.ownerCount)
const realtimePropertyCount = computed(() => kpiState.value.propertyCount)
const realtimeRenterCount = computed(() => kpiState.value.renterCount)
const realtimeMaintenanceCount = computed(() => kpiState.value.maintenanceCount)
const realtimeRevenue = computed(() => kpiState.value.monthlyRevenue)

// Existing API-fetched values
const totalOwnersCount = computed(() => ownerStore.totalOwners)
const totalPropertiesCount = computed(() => propertyStore.totalProperties)
const activeRentersCount = ref(0)
const maintenanceRequestsCount = ref(0)
const monthlyRevenue = ref(0)

// Use realtime data if available, fallback to API data
const displayOwnerCount = computed(() =>
  realtimeOwnerCount.value || totalOwnersCount.value
)

const displayPropertyCount = computed(() =>
  realtimePropertyCount.value || totalPropertiesCount.value
)

const displayRenterCount = computed(() =>
  realtimeRenterCount.value || activeRentersCount.value
)

const displayMaintenanceCount = computed(() =>
  realtimeMaintenanceCount.value || maintenanceRequestsCount.value
)

const displayRevenue = computed(() =>
  realtimeRevenue.value || monthlyRevenue.value
)

// Visual indicator state
const showRealtimeIndicator = ref(false)
const recentlyUpdatedKPIs = ref<Set<string>>(new Set())

// Handle KPI updates
const handleKPIUpdate = (update: KPIUpdateEvent) => {
  // Show global update indicator
  showRealtimeIndicator.value = true
  setTimeout(() => {
    showRealtimeIndicator.value = false
  }, 2000)

  // Mark specific KPI as recently updated
  recentlyUpdatedKPIs.value.add(update.kpi_type)
  setTimeout(() => {
    recentlyUpdatedKPIs.value.delete(update.kpi_type)
  }, 3000)

  // Optional: Show toast for significant changes
  if (update.kpi_type === 'owner' && update.change_reason === 'created') {
    toast.success(`New property owner added (Total: ${update.new_count})`, 'Dashboard Updated')
  }
}

// Fetch initial dashboard data
const fetchDashboardStats = async () => {
  try {
    const [leaseStats, invoiceStats] = await Promise.all([
      leaseApi.getLeaseStatistics(),
      financialApi.getInvoiceStatistics()
    ])

    activeRentersCount.value = leaseStats.active_leases || 0
    monthlyRevenue.value = invoiceStats.current_month_total || 0
  } catch (error) {
    console.error('Failed to fetch dashboard stats:', error)
  }
}

// Initialize
onMounted(async () => {
  // Load initial data from API
  await Promise.all([
    ownerStore.fetchOwners(),
    propertyStore.fetchProperties(),
    fetchDashboardStats()
  ])

  // Connect to WebSocket after auth is ready
  if (authStore.token) {
    connect()

    // Subscribe to all KPI updates
    const unsubscribe = subscribe('*', handleKPIUpdate)

    // Cleanup on unmount
    onUnmounted(() => {
      unsubscribe()
      disconnect()
    })
  }

  // Watch for connection status changes
  watch(isConnected, (connected) => {
    if (connected) {
      console.log('✅ Dashboard realtime updates connected')
    } else {
      console.warn('⚠️  Dashboard realtime updates disconnected')
    }
  })
})
</script>

<template>
  <div class="p-6">
    <!-- Connection Status Indicator -->
    <div
      v-if="isConnected"
      class="mb-4 flex items-center text-sm text-success-600"
    >
      <div class="h-2 w-2 rounded-full bg-success-600 mr-2 animate-pulse"></div>
      <span>Live updates enabled</span>
      <span
        v-if="showRealtimeIndicator"
        class="ml-2 text-xs text-gray-500 animate-pulse"
      >
        (updating...)
      </span>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Property Owners -->
      <div
        class="card p-6 transition-all duration-300"
        :class="{
          'ring-2 ring-primary-500': recentlyUpdatedKPIs.has('owner'),
          'ring-2 ring-blue-400': !recentlyUpdatedKPIs.has('owner')
        }"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-500">Property Owners</p>
            <p
              class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
              :class="{ 'scale-110': recentlyUpdatedKPIs.has('owner') }"
            >
              {{ displayOwnerCount }}
            </p>
            <p class="text-xs text-gray-400 mt-1">
              {{ displayPropertyCount }} properties managed
            </p>
          </div>
          <div class="flex-shrink-0">
            <!-- Icon -->
          </div>
        </div>
      </div>

      <!-- Total Properties -->
      <div
        class="card p-6 transition-all duration-300"
        :class="{ 'ring-2 ring-blue-500': recentlyUpdatedKPIs.has('property') }"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-500">Total Properties</p>
            <p
              class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
              :class="{ 'scale-110': recentlyUpdatedKPIs.has('property') }"
            >
              {{ displayPropertyCount }}
            </p>
          </div>
        </div>
      </div>

      <!-- Active Renters -->
      <div
        class="card p-6 transition-all duration-300"
        :class="{ 'ring-2 ring-blue-500': recentlyUpdatedKPIs.has('renter') }"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-500">Active Renters</p>
            <p
              class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
              :class="{ 'scale-110': recentlyUpdatedKPIs.has('renter') }"
            >
              {{ displayRenterCount }}
            </p>
          </div>
        </div>
      </div>

      <!-- Maintenance Requests -->
      <div
        class="card p-6 transition-all duration-300"
        :class="{ 'ring-2 ring-blue-500': recentlyUpdatedKPIs.has('maintenance') }"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <p class="text-sm font-medium text-gray-500">Maintenance Requests</p>
            <p
              class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
              :class="{ 'scale-110': recentlyUpdatedKPIs.has('maintenance') }"
            >
              {{ displayMaintenanceCount }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Monthly Revenue -->
    <div
      class="card p-6 mb-8 transition-all duration-300"
      :class="{ 'ring-2 ring-green-500': recentlyUpdatedKPIs.has('revenue') }"
    >
      <div class="flex items-center justify-between">
        <div class="flex-1">
          <p class="text-sm font-medium text-gray-500">Monthly Revenue</p>
          <p
            class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
            :class="{ 'scale-110': recentlyUpdatedKPIs.has('revenue') }"
          >
            {{ formatCurrency(displayRevenue) }}
          </p>
        </div>
      </div>
    </div>

    <!-- Rest of dashboard content -->
  </div>
</template>

<style scoped>
.transition-all {
  transition-property: all;
  transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
  transition-duration: 300ms;
}
</style>
```

---

## Phase 3: Financial KPIs (Week 5)

### 3.1 Financial Module Integration

**File**: `internal/modules/financial/application/services/base_invoice_service.go` (update)

```go
func (s *BaseInvoiceService) CreateInvoice(ctx context.Context, cmd CreateInvoiceCommand) (*domain.Invoice, error) {
    // ... existing creation logic ...

    invoice, err := s.repo.Create(ctx, invoice)
    if err != nil {
        return nil, err
    }

    // Track revenue KPI
    month := invoice.DueDate.Format("2006-01")
    go func() {
        if err := s.kpiTracker.TrackRevenue(context.Background(), invoice.TenantID, month, &invoice.ID, "invoice_created"); err != nil {
            s.logger.Error("Failed to track revenue", "error", err)
        }
    }()

    return invoice, nil
}

func (s *PaymentService) RecordPayment(ctx context.Context, cmd RecordPaymentCommand) error {
    // ... payment recording logic ...

    // Track revenue update
    month := time.Now().Format("2006-01")
    go func() {
        if err := s.kpiTracker.TrackRevenue(context.Background(), payment.TenantID, month, &payment.InvoiceID, "payment_received"); err != nil {
            s.logger.Error("Failed to track revenue", "error", err)
        }
    }()

    return nil
}
```

### 3.2 Maintenance Module Integration

**File**: `internal/modules/maintenance/application/services/maintenance_service.go` (update)

```go
func (s *MaintenanceService) CreateRequest(ctx context.Context, cmd CreateMaintenanceRequestCommand) (*domain.MaintenanceRequest, error) {
    // ... creation logic ...

    request, err := s.repo.Create(ctx, request)
    if err != nil {
        return nil, err
    }

    // Track maintenance count
    go func() {
        if err := s.kpiTracker.TrackMaintenanceCount(context.Background(), request.TenantID, request.Status, "created"); err != nil {
            s.logger.Error("Failed to track maintenance count", "error", err)
        }
    }()

    return request, nil
}

func (s *MaintenanceService) UpdateStatus(ctx context.Context, requestID domain.ID, newStatus string) error {
    // ... update logic ...

    // Track maintenance count after status change
    go func() {
        if err := s.kpiTracker.TrackMaintenanceCount(context.Background(), request.TenantID, newStatus, "status_changed"); err != nil {
            s.logger.Error("Failed to track maintenance count", "error", err)
        }
    }()

    return nil
}
```

---

## Phase 4: Enhanced UX (Week 6-7)

### 4.1 Visual Change Indicators

**File**: `frontend/maagi-ui/src/features/dashboard/components/KPICard.vue` (new component)

```vue
<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ArrowUpIcon, ArrowDownIcon } from '@heroicons/vue/24/solid'

interface Props {
  title: string
  value: number | string
  subtitle?: string
  icon?: any
  trend?: 'up' | 'down' | 'neutral'
  isUpdating?: boolean
  formatValue?: (value: number | string) => string
}

const props = withDefaults(defineProps<Props>(), {
  trend: 'neutral',
  isUpdating: false,
  formatValue: (v) => String(v)
})

const showPulse = ref(false)

watch(() => props.isUpdating, (updating) => {
  if (updating) {
    showPulse.value = true
    setTimeout(() => {
      showPulse.value = false
    }, 3000)
  }
})
</script>

<template>
  <div
    class="card p-6 transition-all duration-300"
    :class="{
      'ring-2 ring-blue-500 shadow-lg': isUpdating,
      'scale-[1.02]': showPulse
    }"
  >
    <div class="flex items-center justify-between">
      <div class="flex-1">
        <div class="flex items-center justify-between">
          <p class="text-sm font-medium text-gray-500">{{ title }}</p>
          <div v-if="trend !== 'neutral'" class="flex items-center text-sm">
            <ArrowUpIcon v-if="trend === 'up'" class="h-4 w-4 text-success-600" />
            <ArrowDownIcon v-if="trend === 'down'" class="h-4 w-4 text-error-600" />
            <span class="ml-1 text-xs text-gray-500">Updated just now</span>
          </div>
        </div>

        <p
          class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300"
          :class="{ 'animate-pulse-scale': showPulse }"
        >
          {{ formatValue ? formatValue(value) : value }}
        </p>

        <p v-if="subtitle" class="text-xs text-gray-400 mt-1">
          {{ subtitle }}
        </p>
      </div>

      <div v-if="icon" class="flex-shrink-0 ml-4">
        <component :is="icon" class="h-12 w-12 text-primary-500" />
      </div>
    </div>

    <!-- Update indicator dot -->
    <div
      v-if="isUpdating"
      class="absolute top-2 right-2 h-3 w-3 rounded-full bg-blue-500 animate-ping"
    ></div>
  </div>
</template>

<style scoped>
@keyframes pulse-scale {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.9;
    transform: scale(1.05);
  }
}

.animate-pulse-scale {
  animation: pulse-scale 0.5s ease-in-out;
}
</style>
```

### 4.2 Connection Status Component

**File**: `frontend/maagi-ui/src/features/dashboard/components/RealtimeStatusIndicator.vue` (new)

```vue
<script setup lang="ts">
import { computed } from 'vue'
import { SignalIcon, SignalSlashIcon } from '@heroicons/vue/24/solid'

interface Props {
  isConnected: boolean
  reconnectAttempts?: number
  showUpdating?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  reconnectAttempts: 0,
  showUpdating: false
})

const statusText = computed(() => {
  if (props.isConnected) {
    return props.showUpdating ? 'Updating...' : 'Live updates enabled'
  }
  if (props.reconnectAttempts > 0) {
    return `Reconnecting... (${props.reconnectAttempts}/5)`
  }
  return 'Disconnected'
})

const statusColor = computed(() => {
  if (props.isConnected) {
    return 'text-success-600'
  }
  if (props.reconnectAttempts > 0) {
    return 'text-warning-600'
  }
  return 'text-error-600'
})
</script>

<template>
  <div
    class="mb-4 flex items-center text-sm"
    :class="statusColor"
  >
    <SignalIcon v-if="isConnected" class="h-4 w-4 mr-2 animate-pulse" />
    <SignalSlashIcon v-else class="h-4 w-4 mr-2" />
    <span>{{ statusText }}</span>
  </div>
</template>
```

---

## Phase 5: Performance & Polish (Week 8)

### 5.1 Event Debouncing

**Backend debouncing**: Prevent rapid-fire events for same KPI

```go
// Add to KPITrackerService
type debouncer struct {
    timers map[string]*time.Timer
    mu     sync.Mutex
}

func (s *KPITrackerService) trackWithDebounce(key string, trackFunc func() error) {
    s.debouncer.mu.Lock()
    defer s.debouncer.mu.Unlock()

    // Cancel existing timer
    if timer, exists := s.debouncer.timers[key]; exists {
        timer.Stop()
    }

    // Set new timer
    s.debouncer.timers[key] = time.AfterFunc(2*time.Second, func() {
        if err := trackFunc(); err != nil {
            s.logger.Error("Debounced tracking failed", "error", err)
        }

        s.debouncer.mu.Lock()
        delete(s.debouncer.timers, key)
        s.debouncer.mu.Unlock()
    })
}
```

### 5.2 Performance Testing

**Load Test Script**: `test/load/dashboard_kpi_load_test.go`

```go
package load

import (
    "context"
    "fmt"
    "sync"
    "testing"
    "time"
)

func TestDashboardKPILoadPerformance(t *testing.T) {
    // Create 100 concurrent users
    numUsers := 100
    duration := 5 * time.Minute

    var wg sync.WaitGroup
    ctx, cancel := context.WithTimeout(context.Background(), duration)
    defer cancel()

    for i := 0; i < numUsers; i++ {
        wg.Add(1)
        go func(userID int) {
            defer wg.Done()
            simulateUser(ctx, userID, t)
        }(i)
    }

    wg.Wait()

    // Assert performance metrics
    // - Message latency < 50ms p95
    // - No dropped messages
    // - CPU usage < 70%
}

func simulateUser(ctx context.Context, userID int, t *testing.T) {
    // Connect WebSocket
    // Trigger KPI changes (create owners, properties, etc.)
    // Measure message receive latency
    // Verify correctness
}
```

---

## Testing Strategy

### Backend Testing

#### Unit Tests
- `kpi_events_test.go`: Event construction and JSON marshaling
- `kpi_tracker_service_test.go`: Service logic with mocked dependencies
- Mock cache and event bus for isolation

#### Integration Tests
- Test KPI tracking with real database
- Verify NATS message publishing
- Test multi-tenant isolation

#### E2E Tests
```bash
# Run E2E test that creates owner and verifies WebSocket event
go test ./test/e2e/dashboard_realtime_test.go -v
```

### Frontend Testing

#### Unit Tests (Vitest)
```bash
npm run test:unit -- useDashboardRealtime
```

Test coverage:
- Composable initialization
- WebSocket connection lifecycle
- Event handling and state updates
- Subscription management
- Error handling

#### E2E Tests (Playwright)

**File**: `frontend/maagi-ui/tests/e2e/dashboard-realtime.spec.ts`

```typescript
import { test, expect } from '@playwright/test'
import { loginAsAgencyAdmin } from './helpers/auth'

test.describe('Dashboard Realtime KPIs', () => {
  test('should show live connection indicator', async ({ page }) => {
    await loginAsAgencyAdmin(page)
    await page.goto('/dashboard')

    // Wait for WebSocket connection
    await page.waitForSelector('text=Live updates enabled', { timeout: 5000 })

    expect(await page.locator('text=Live updates enabled').isVisible()).toBe(true)
  })

  test('should update owner count in realtime', async ({ page, context }) => {
    await loginAsAgencyAdmin(page)
    await page.goto('/dashboard')

    // Get initial owner count
    const initialCount = await page.locator('[data-testid="owner-count"]').textContent()

    // Open new tab and create owner
    const newPage = await context.newPage()
    await loginAsAgencyAdmin(newPage)
    await newPage.goto('/owners/create')

    // Fill and submit form
    await newPage.fill('[name="email"]', 'newowner@test.com')
    // ... fill other fields
    await newPage.click('button[type="submit"]')

    // Wait for success
    await newPage.waitForSelector('text=Owner created successfully')

    // Switch back to dashboard and verify count updated
    await page.waitForTimeout(2000) // Wait for WebSocket message
    const newCount = await page.locator('[data-testid="owner-count"]').textContent()

    expect(Number(newCount)).toBe(Number(initialCount) + 1)
  })

  test('should show visual update indicator', async ({ page }) => {
    await loginAsAgencyAdmin(page)
    await page.goto('/dashboard')

    // Trigger KPI update (implementation depends on test setup)
    // ...

    // Verify ring animation appears
    await expect(page.locator('.ring-2.ring-blue-500')).toBeVisible()
  })
})
```

---

## Deployment Plan

### Pre-Deployment Checklist

- [ ] All unit tests pass
- [ ] All integration tests pass
- [ ] E2E tests pass
- [ ] Load testing completed
- [ ] Database indexes created for KPI queries
- [ ] NATS topics configured
- [ ] Feature flag created: `enable_realtime_dashboard_kpis`
- [ ] Monitoring dashboards updated
- [ ] Documentation updated

### Deployment Steps

#### 1. Backend Deployment

```bash
# Deploy with feature flag disabled
export ENABLE_REALTIME_DASHBOARD_KPIS=false
make deploy-staging

# Verify health
curl http://staging-api/health

# Enable feature flag
kubectl set env deployment/maagi-api ENABLE_REALTIME_DASHBOARD_KPIS=true

# Monitor logs
kubectl logs -f deployment/maagi-api | grep KPI
```

#### 2. Frontend Deployment

```bash
# Build with environment variable
VITE_ENABLE_REALTIME_KPIS=true npm run build

# Deploy to staging
make deploy-frontend-staging

# Verify WebSocket connection
# Open browser console, check for "[DashboardRealtime] Connected"
```

#### 3. Production Rollout

**Phase 1: Canary (10% traffic)**
- Enable for 10% of users
- Monitor for 24 hours
- Check metrics: latency, error rate, CPU usage

**Phase 2: Gradual Rollout (50% traffic)**
- Enable for 50% of users
- Monitor for 48 hours

**Phase 3: Full Rollout (100% traffic)**
- Enable for all users
- Monitor for 1 week
- Collect user feedback

### Rollback Procedure

```bash
# Disable feature flag
kubectl set env deployment/maagi-api ENABLE_REALTIME_DASHBOARD_KPIS=false

# Restart pods
kubectl rollout restart deployment/maagi-api

# Verify old behavior restored
```

---

## Troubleshooting Guide

### Issue: WebSocket Not Connecting

**Symptoms**: Frontend shows "Disconnected" status

**Debugging Steps**:
1. Check browser console for WebSocket errors
2. Verify auth token is valid: `localStorage.getItem('token')`
3. Test WebSocket endpoint manually:
   ```bash
   wscat -c "ws://localhost:8080/ws?token=YOUR_TOKEN"
   ```
4. Check backend logs: `kubectl logs deployment/maagi-api | grep WebSocket`

**Common Causes**:
- Expired JWT token
- CORS/proxy configuration
- WebSocket endpoint not exposed

### Issue: KPI Events Not Publishing

**Symptoms**: Backend tracks changes but frontend doesn't update

**Debugging Steps**:
1. Check NATS connection:
   ```bash
   nats stream ls
   nats stream info KPI_EVENTS
   ```
2. Verify event publishing in logs:
   ```bash
   kubectl logs deployment/maagi-api | grep "Publishing.*count change event"
   ```
3. Check WebSocket hub is subscribing:
   ```bash
   kubectl logs deployment/maagi-api | grep "Subscribed to KPI topic"
   ```

**Common Causes**:
- NATS JetStream not configured
- Topic mismatch
- Event bus not initialized

### Issue: Incorrect KPI Counts

**Symptoms**: Displayed count doesn't match database

**Debugging Steps**:
1. Query database directly:
   ```sql
   SELECT COUNT(*) FROM user_management.owners WHERE tenant_id = '...' AND deleted_at IS NULL;
   ```
2. Check cache values:
   ```bash
   redis-cli GET "kpi:owners:TENANT_ID"
   ```
3. Clear cache and verify recount:
   ```bash
   redis-cli DEL "kpi:owners:TENANT_ID"
   ```

**Common Causes**:
- Stale cache
- Race condition in tracking
- Multi-tenant query issues

### Issue: High WebSocket Latency

**Symptoms**: KPI updates delayed by >2 seconds

**Debugging Steps**:
1. Check NATS latency:
   ```bash
   nats bench kpi.> --pub 100 --sub 100
   ```
2. Monitor backend goroutines:
   ```bash
   curl http://localhost:8080/debug/pprof/goroutine
   ```
3. Check database query performance:
   ```sql
   EXPLAIN ANALYZE SELECT COUNT(*) FROM user_management.owners WHERE tenant_id = '...';
   ```

**Common Causes**:
- Slow database queries (missing indexes)
- Too many goroutines (tracking without debouncing)
- NATS connection issues

---

## Success Metrics

Track these metrics in Grafana:

1. **Realtime Accuracy**: % of KPIs updated within 2 seconds
2. **Connection Stability**: WebSocket uptime %
3. **Message Delivery**: % of messages delivered successfully
4. **Latency**: p95 latency for WebSocket messages
5. **User Engagement**: Reduction in manual page refreshes

**Target SLOs**:
- Realtime Accuracy: >95%
- Connection Stability: >99%
- Message Delivery: >99.9%
- Latency: <50ms p95
- User Engagement: 80% reduction in refreshes

---

## References

- [Realtime Dashboard KPIs Proposal](../../../proposals/agency-portal/realtime-dashboard-kpis-proposal.md)
- [Progress Tracker](./realtime-kpis-progress-tracker.md)
- NATS JetStream Docs: https://docs.nats.io/nats-concepts/jetstream
- WebSocket API: https://developer.mozilla.org/en-US/docs/Web/API/WebSocket

---

**Document Version**: 1.0
**Last Updated**: 2025-03-11
**Status**: Ready for Implementation
