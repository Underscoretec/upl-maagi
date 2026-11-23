# MAGGI Real Estate Management System - Architecture & Design Document

## 1. Executive Summary

This document outlines the high-level architecture for the MAGGI Real Estate Management System, a production-grade, modular monolith platform designed to revolutionize property and rental management operations. The architecture emphasizes simplicity, maintainability, and operational efficiency while supporting complex business workflows across multiple stakeholders.

## 2. Architecture Overview

### 2.1 Architecture Style
- **Primary Pattern**: Modular Monolith with Domain-Driven Design
- **Secondary Patterns**: 
  - Event-Driven Communication (Internal)
  - CQRS for complex queries
  - Repository Pattern for data access
  - Service Layer Pattern
  - API Gateway Pattern (for external access)

### 2.2 Key Architecture Principles
1. **Modular Design**: Clear module boundaries with high cohesion
2. **Domain-Driven**: Business logic encapsulated in domain model
3. **Database per Module**: Logical separation via schemas
4. **Event-Driven Communication**: Loose coupling between modules
5. **Simple Deployment**: Single deployable unit
6. **Progressive Complexity**: Start simple, evolve as needed
7. **Security by Design**: Built-in security at every layer

### 2.3 Why Modular Monolith?
- **Operational Simplicity**: Single deployment, monitoring, debugging
- **Transactional Consistency**: ACID transactions across modules when needed
- **Lower Latency**: No network calls between modules
- **Easier Development**: Simpler local development and testing
- **Cost Effective**: Lower infrastructure and operational costs
- **Future Migration Path**: Can evolve to microservices if needed

## 3. System Architecture Diagram

```mermaid
graph TB
    subgraph "Client Layer"
        WEB[Web Application - React]
        MOBILE[Mobile Apps - React Native]
        PARTNER[Partner APIs]
    end
    
    subgraph "API Gateway"
        NGINX[Nginx/Load Balancer]
        AUTH[Authentication Middleware]
    end
    
    subgraph "Application Layer - Modular Monolith"
        API[REST API Layer]
        
        subgraph "Business Modules"
            PROP[Property Module]
            RENTAL[Rental Module]
            FIN[Financial Module]
            TAX[Tax Module]
            MAINT[Maintenance Module]
            OWNER[Owner Module]
            TENANT[Tenant Module]
            LEGAL[Legal Module]
        end
        
        subgraph "Cross-Cutting Concerns"
            EVENTS[Event Bus - In-Memory]
            SHARED[Shared Kernel]
            AUTH_SVC[Auth Service]
            AUDIT[Audit Service]
        end
    end
    
    subgraph "Data Layer"
        subgraph "PostgreSQL Database"
            PROP_DB[(Property Schema)]
            RENTAL_DB[(Rental Schema)]
            FIN_DB[(Financial Schema)]
            TAX_DB[(Tax Schema)]
            SHARED_DB[(Shared Schema)]
        end
        
        REDIS[(Redis Cache)]
        S3[Object Storage]
    end
    
    subgraph "Background Jobs"
        QUEUE[Job Queue - Bull/Redis]
        WORKERS[Background Workers]
    end
    
    subgraph "External Integrations"
        BANK[Banking APIs]
        GOVT[Government APIs]
        PAY[Payment Gateways]
        SMS[SMS/Email Services]
    end
    
    WEB --> NGINX
    MOBILE --> NGINX
    PARTNER --> NGINX
    
    NGINX --> AUTH
    AUTH --> API
    
    API --> PROP
    API --> RENTAL
    API --> FIN
    
    PROP --> EVENTS
    RENTAL --> EVENTS
    FIN --> EVENTS
    
    PROP --> PROP_DB
    RENTAL --> RENTAL_DB
    FIN --> FIN_DB
    
    API --> REDIS
    API --> S3
    
    FIN --> QUEUE
    QUEUE --> WORKERS
    
    WORKERS --> BANK
    WORKERS --> PAY
    WORKERS --> SMS
```

## 4. Technology Stack

### 4.1 Core Backend Application
- **Language**: Go 1.21+ 
- **Framework**: Gin or Fiber (high performance HTTP framework)
- **API**: REST with OpenAPI 3.0 specification (using swaggo/swag)
- **Validation**: go-playground/validator
- **ORM**: GORM or SQLBoiler
- **Testing**: Testify + httptest
- **Configuration**: Viper for config management
- **Logging**: Zap (structured logging)

### 4.2 Data Persistence
- **Primary Database**: PostgreSQL 15+
  - Schema per module isolation
  - JSONB for flexible data
  - Full-text search capabilities
- **Caching**: Redis 7+
  - Session management
  - Query result caching
  - Distributed locks
- **Object Storage**: MinIO or AWS S3
  - Documents and images
  - Backup storage

### 4.3 Module Communication
- **Message Bus**: NATS 2.10+ (JetStream for persistence)
- **Background Jobs**: Asynq (Redis-backed) or River
- **Scheduled Tasks**: Cron jobs with GORM
- **Inter-module Calls**: Direct function calls within monolith
- **Real-time Updates**: NATS WebSocket proxy or Server-Sent Events

### 4.4 Infrastructure & DevOps
- **Container**: Docker (multi-stage builds)
- **Reverse Proxy**: Nginx or Traefik
- **Process Manager**: systemd (production)
- **CI/CD**: GitHub Actions / GitLab CI
- **Monitoring**: Prometheus + Grafana
- **Logging**: Zap + ELK Stack or Loki
- **APM**: Jaeger for tracing
- **Metrics**: OpenTelemetry

### 4.5 Frontend Technologies (Recommended: Vue.js)
- **Framework**: Vue.js 3 with Composition API + TypeScript
- **Build Tool**: Vite 4+
- **UI Library**: Vuetify 3 or Quasar 2
- **State Management**: Pinia
- **Forms**: VeeValidate + Yup validation
- **HTTP Client**: Axios with interceptors
- **Real-time**: NATS WebSocket client or EventSource (SSE)
- **Charts**: Chart.js + vue-chartjs
- **Testing**: Vitest + Vue Testing Library

### 4.6 Alternative Frontend (Performance-First: SvelteKit)
- **Framework**: SvelteKit with TypeScript
- **UI Components**: Skeleton UI + Custom components
- **Styling**: Tailwind CSS
- **Forms**: Superforms
- **HTTP Client**: Native fetch API
- **Real-time**: Server-Sent Events + WebSocket
- **Charts**: D3.js with Svelte wrappers
- **Testing**: Playwright + Vitest

## 5. Module Architecture

### 5.1 Go Module Structure
```
cmd/
├── api/              # Main application entry point
│   └── main.go
├── migrate/          # Database migration tool
│   └── main.go
└── worker/           # Background job worker
    └── main.go

internal/
├── modules/
│   ├── property/
│   │   ├── domain/
│   │   │   ├── entities.go
│   │   │   ├── value_objects.go
│   │   │   ├── events.go
│   │   │   └── repository.go
│   │   ├── application/
│   │   │   ├── service.go
│   │   │   ├── dto.go
│   │   │   └── handlers.go
│   │   ├── infrastructure/
│   │   │   ├── repository_impl.go
│   │   │   └── persistence.go
│   │   └── presentation/
│   │       ├── http_handler.go
│   │       ├── routes.go
│   │       └── validators.go
│   ├── rental/
│   ├── financial/
│   └── [other modules]/
├── shared/
│   ├── kernel/
│   │   ├── types.go
│   │   ├── errors.go
│   │   └── events.go
│   ├── infrastructure/
│   │   ├── database/
│   │   ├── cache/
│   │   ├── nats/
│   │   └── storage/
│   └── utils/
│       ├── logger/
│       ├── config/
│       └── middleware/
├── api/
│   ├── router.go
│   ├── middleware.go
│   └── docs/          # Swagger docs
└── migrations/
    └── [migration files]

pkg/                   # Public packages (if needed)
└── client/           # Go SDK for external consumption

web/                  # Frontend application
├── src/
├── public/
├── package.json
└── [Vue.js/SvelteKit files]
```

### 5.2 Property Module (Go Implementation)

#### Domain Layer
```go
// internal/modules/property/domain/entities.go
package domain

import (
    "time"
    "github.com/google/uuid"
    "database/sql/driver"
    "encoding/json"
)

type Property struct {
    ID          uuid.UUID     `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    ExternalID  string        `json:"external_id" gorm:"unique"`
    Address     Address       `json:"address" gorm:"type:jsonb"`
    OwnerID     uuid.UUID     `json:"owner_id" gorm:"type:uuid;not null"`
    Type        PropertyType  `json:"type" gorm:"type:varchar(50)"`
    Features    Features      `json:"features" gorm:"type:jsonb"`
    Status      PropertyStatus `json:"status" gorm:"type:varchar(50);default:'available'"`
    CreatedAt   time.Time     `json:"created_at"`
    UpdatedAt   time.Time     `json:"updated_at"`
    CreatedBy   uuid.UUID     `json:"created_by" gorm:"type:uuid"`
    UpdatedBy   uuid.UUID     `json:"updated_by" gorm:"type:uuid"`
    Documents   []PropertyDocument `json:"documents" gorm:"foreignKey:PropertyID"`
    Images      []PropertyImage    `json:"images" gorm:"foreignKey:PropertyID"`
}

// Value Objects
type Address struct {
    Street      string  `json:"street"`
    City        string  `json:"city"`
    District    string  `json:"district"`
    PostalCode  string  `json:"postal_code"`
    Country     string  `json:"country"`
    Coordinates *LatLng `json:"coordinates,omitempty"`
}

type PropertyType string

const (
    PropertyTypeLand      PropertyType = "land"
    PropertyTypeVilla     PropertyType = "villa"
    PropertyTypeApartment PropertyType = "apartment"
    PropertyTypeBuilding  PropertyType = "building"
)

// Domain Events
type PropertyRegisteredEvent struct {
    PropertyID  uuid.UUID `json:"property_id"`
    OwnerID     uuid.UUID `json:"owner_id"`
    Address     Address   `json:"address"`
    OccurredAt  time.Time `json:"occurred_at"`
    EventType   string    `json:"event_type"`
}

func NewPropertyRegisteredEvent(property *Property) *PropertyRegisteredEvent {
    return &PropertyRegisteredEvent{
        PropertyID: property.ID,
        OwnerID:    property.OwnerID,
        Address:    property.Address,
        OccurredAt: time.Now(),
        EventType:  "property.registered",
    }
}
```

#### Application Layer
```go
// internal/modules/property/application/service.go
package application

import (
    "context"
    "fmt"
    
    "github.com/google/uuid"
    "maagi/internal/modules/property/domain"
    "maagi/internal/shared/kernel"
)

type PropertyService struct {
    repo      domain.PropertyRepository
    eventBus  kernel.EventBus
    logger    kernel.Logger
}

func NewPropertyService(
    repo domain.PropertyRepository,
    eventBus kernel.EventBus,
    logger kernel.Logger,
) *PropertyService {
    return &PropertyService{
        repo:     repo,
        eventBus: eventBus,
        logger:   logger,
    }
}

func (s *PropertyService) CreateProperty(ctx context.Context, dto CreatePropertyDTO) (*domain.Property, error) {
    // Validate DTO
    if err := dto.Validate(); err != nil {
        return nil, kernel.NewValidationError("invalid property data", err)
    }
    
    // Create domain entity
    property := &domain.Property{
        ID:         uuid.New(),
        ExternalID: dto.ExternalID,
        Address:    dto.Address,
        OwnerID:    dto.OwnerID,
        Type:       dto.Type,
        Features:   dto.Features,
        Status:     domain.PropertyStatusAvailable,
        CreatedBy:  kernel.GetUserIDFromContext(ctx),
    }
    
    // Save to repository
    if err := s.repo.Save(ctx, property); err != nil {
        s.logger.Error("failed to save property", "error", err)
        return nil, err
    }
    
    // Publish domain event
    event := domain.NewPropertyRegisteredEvent(property)
    if err := s.eventBus.Publish(ctx, event); err != nil {
        s.logger.Warn("failed to publish event", "event", event, "error", err)
    }
    
    s.logger.Info("property created", "property_id", property.ID)
    return property, nil
}

func (s *PropertyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Property, error) {
    property, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    return property, nil
}

func (s *PropertyService) SearchProperties(ctx context.Context, criteria SearchCriteria) ([]*domain.Property, error) {
    return s.repo.Search(ctx, criteria)
}
```

#### Infrastructure Layer
```go
// internal/modules/property/infrastructure/repository_impl.go
package infrastructure

import (
    "context"
    "maagi/internal/modules/property/domain"
    "gorm.io/gorm"
    "github.com/google/uuid"
)

type PropertyRepositoryImpl struct {
    db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) domain.PropertyRepository {
    return &PropertyRepositoryImpl{db: db}
}

func (r *PropertyRepositoryImpl) Save(ctx context.Context, property *domain.Property) error {
    return r.db.WithContext(ctx).Save(property).Error
}

func (r *PropertyRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*domain.Property, error) {
    var property domain.Property
    err := r.db.WithContext(ctx).
        Preload("Documents").
        Preload("Images").
        First(&property, id).Error
    if err != nil {
        return nil, err
    }
    return &property, nil
}

func (r *PropertyRepositoryImpl) Search(ctx context.Context, criteria application.SearchCriteria) ([]*domain.Property, error) {
    query := r.db.WithContext(ctx).Model(&domain.Property{})
    
    if criteria.OwnerID != nil {
        query = query.Where("owner_id = ?", *criteria.OwnerID)
    }
    
    if criteria.Status != "" {
        query = query.Where("status = ?", criteria.Status)
    }
    
    if criteria.Type != "" {
        query = query.Where("type = ?", criteria.Type)
    }
    
    var properties []*domain.Property
    err := query.Find(&properties).Error
    return properties, err
}
```

#### Presentation Layer
```go
// internal/modules/property/presentation/http_handler.go
package presentation

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "maagi/internal/modules/property/application"
)

type PropertyHandler struct {
    service *application.PropertyService
}

func NewPropertyHandler(service *application.PropertyService) *PropertyHandler {
    return &PropertyHandler{service: service}
}

// @Summary Create property
// @Tags properties
// @Accept json
// @Produce json
// @Param property body CreatePropertyRequest true "Property data"
// @Success 201 {object} PropertyResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/properties [post]
func (h *PropertyHandler) CreateProperty(c *gin.Context) {
    var req CreatePropertyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "validation_error",
            Message: err.Error(),
        })
        return
    }
    
    dto := application.CreatePropertyDTO{
        ExternalID: req.ExternalID,
        Address:    req.Address,
        OwnerID:    req.OwnerID,
        Type:       req.Type,
        Features:   req.Features,
    }
    
    property, err := h.service.CreateProperty(c.Request.Context(), dto)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error:   "internal_error",
            Message: err.Error(),
        })
        return
    }
    
    c.JSON(http.StatusCreated, PropertyResponse{
        Success: true,
        Data:    property,
    })
}

// @Summary Get property by ID
// @Tags properties
// @Produce json
// @Param id path string true "Property ID"
// @Success 200 {object} PropertyResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/properties/{id} [get]
func (h *PropertyHandler) GetProperty(c *gin.Context) {
    idStr := c.Param("id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "invalid_id",
            Message: "Invalid property ID format",
        })
        return
    }
    
    property, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        c.JSON(http.StatusNotFound, ErrorResponse{
            Error:   "not_found",
            Message: "Property not found",
        })
        return
    }
    
    c.JSON(http.StatusOK, PropertyResponse{
        Success: true,
        Data:    property,
    })
}
```

### 5.3 NATS Event Bus Integration

#### NATS Configuration
```go
// internal/shared/infrastructure/nats/client.go
package nats

import (
    "context"
    "encoding/json"
    "time"
    
    "github.com/nats-io/nats.go"
    "github.com/nats-io/nats.go/jetstream"
)

type NATSEventBus struct {
    conn *nats.Conn
    js   jetstream.JetStream
    logger kernel.Logger
}

func NewNATSEventBus(url string, logger kernel.Logger) (*NATSEventBus, error) {
    // Connect to NATS
    conn, err := nats.Connect(url,
        nats.ReconnectWait(time.Second*2),
        nats.MaxReconnects(10),
    )
    if err != nil {
        return nil, err
    }
    
    // Create JetStream context
    js, err := jetstream.New(conn)
    if err != nil {
        return nil, err
    }
    
    // Create streams
    if err := createStreams(js); err != nil {
        return nil, err
    }
    
    return &NATSEventBus{
        conn:   conn,
        js:     js,
        logger: logger,
    }, nil
}

func (n *NATSEventBus) Publish(ctx context.Context, event kernel.DomainEvent) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }
    
    subject := fmt.Sprintf("events.%s", event.GetType())
    _, err = n.js.Publish(ctx, subject, data)
    if err != nil {
        n.logger.Error("failed to publish event", "event", event.GetType(), "error", err)
        return err
    }
    
    n.logger.Debug("event published", "subject", subject, "event_id", event.GetID())
    return nil
}

func (n *NATSEventBus) Subscribe(subject string, handler func([]byte) error) error {
    consumer, err := n.js.CreateConsumer(ctx, "EVENTS", jetstream.ConsumerConfig{
        FilterSubject: subject,
        Durable:       fmt.Sprintf("%s-consumer", subject),
        AckPolicy:     jetstream.AckExplicitPolicy,
        MaxDeliver:    3,
    })
    if err != nil {
        return err
    }
    
    _, err = consumer.Consume(func(msg jetstream.Msg) {
        if err := handler(msg.Data()); err != nil {
            n.logger.Error("failed to handle message", "error", err)
            msg.Nak()
            return
        }
        msg.Ack()
    })
    
    return err
}

func createStreams(js jetstream.JetStream) error {
    // Create main events stream
    _, err := js.CreateStream(context.Background(), jetstream.StreamConfig{
        Name:        "EVENTS",
        Subjects:    []string{"events.>"},
        Retention:   jetstream.LimitsPolicy,
        MaxAge:      time.Hour * 24 * 30, // 30 days
        MaxBytes:    1024 * 1024 * 100,   // 100MB
        Storage:     jetstream.FileStorage,
    })
    
    return err
}
```

#### Rental Module with NATS
```go
// internal/modules/rental/application/service.go
package application

import (
    "context"
    "maagi/internal/modules/rental/domain"
    "maagi/internal/modules/property/application" // Direct module dependency
    "maagi/internal/shared/kernel"
)

type RentalService struct {
    repo            domain.LeaseRepository
    propertyService *property.PropertyService  // Direct dependency
    eventBus        kernel.EventBus
    logger          kernel.Logger
}

func NewRentalService(
    repo domain.LeaseRepository,
    propertyService *property.PropertyService,
    eventBus kernel.EventBus,
    logger kernel.Logger,
) *RentalService {
    return &RentalService{
        repo:            repo,
        propertyService: propertyService,
        eventBus:        eventBus,
        logger:          logger,
    }
}

func (s *RentalService) CreateLease(ctx context.Context, dto CreateLeaseDTO) (*domain.LeaseAgreement, error) {
    // Direct call to property module (synchronous)
    property, err := s.propertyService.GetByID(ctx, dto.PropertyID)
    if err != nil {
        return nil, kernel.NewNotFoundError("property not found")
    }
    
    // Validate property is available
    if property.Status != domain.PropertyStatusAvailable {
        return nil, kernel.NewBusinessRuleError("property not available for rent")
    }
    
    // Create lease agreement
    lease := &domain.LeaseAgreement{
        ID:              uuid.New(),
        PropertyID:      dto.PropertyID,
        TenantID:        dto.TenantID,
        StartDate:       dto.StartDate,
        EndDate:         dto.EndDate,
        MonthlyRent:     dto.MonthlyRent,
        SecurityDeposit: dto.SecurityDeposit,
        Status:          domain.LeaseStatusActive,
        CreatedBy:       kernel.GetUserIDFromContext(ctx),
    }
    
    // Save to repository
    if err := s.repo.Save(ctx, lease); err != nil {
        s.logger.Error("failed to save lease", "error", err)
        return nil, err
    }
    
    // Publish domain event (asynchronous via NATS)
    event := domain.NewLeaseCreatedEvent(lease)
    if err := s.eventBus.Publish(ctx, event); err != nil {
        s.logger.Warn("failed to publish lease created event", "lease_id", lease.ID, "error", err)
    }
    
    s.logger.Info("lease created", "lease_id", lease.ID, "property_id", property.ID)
    return lease, nil
}
```

#### Financial Module Event Handling
```go
// internal/modules/financial/application/event_handlers.go
package application

import (
    "context"
    "encoding/json"
    "maagi/internal/modules/rental/domain" // For event types
    "maagi/internal/modules/financial/application"
)

type FinancialEventHandlers struct {
    accountService application.AccountService
    invoiceService application.InvoiceService
    logger         kernel.Logger
}

func NewFinancialEventHandlers(
    accountService application.AccountService,
    invoiceService application.InvoiceService,
    logger kernel.Logger,
) *FinancialEventHandlers {
    return &FinancialEventHandlers{
        accountService: accountService,
        invoiceService: invoiceService,
        logger:         logger,
    }
}

// RegisterHandlers subscribes to NATS events
func (h *FinancialEventHandlers) RegisterHandlers(eventBus kernel.EventBus) error {
    // Handle lease created events
    if err := eventBus.Subscribe("events.lease.created", h.handleLeaseCreated); err != nil {
        return err
    }
    
    // Handle rent payment events
    if err := eventBus.Subscribe("events.rent.payment.received", h.handleRentPaymentReceived); err != nil {
        return err
    }
    
    return nil
}

func (h *FinancialEventHandlers) handleLeaseCreated(data []byte) error {
    var event rental.LeaseCreatedEvent
    if err := json.Unmarshal(data, &event); err != nil {
        h.logger.Error("failed to unmarshal lease created event", "error", err)
        return err
    }
    
    ctx := context.Background()
    
    // Create tenant account
    if err := h.accountService.CreateTenantAccount(ctx, event.TenantID, event.LeaseID); err != nil {
        h.logger.Error("failed to create tenant account", "tenant_id", event.TenantID, "error", err)
        return err
    }
    
    // Generate first invoice
    if err := h.invoiceService.GenerateRentInvoice(ctx, event.LeaseID); err != nil {
        h.logger.Error("failed to generate rent invoice", "lease_id", event.LeaseID, "error", err)
        return err
    }
    
    h.logger.Info("handled lease created event", "lease_id", event.LeaseID)
    return nil
}

func (h *FinancialEventHandlers) handleRentPaymentReceived(data []byte) error {
    var event rental.RentPaymentReceivedEvent
    if err := json.Unmarshal(data, &event); err != nil {
        return err
    }
    
    ctx := context.Background()
    
    // Update tenant account balance
    if err := h.accountService.RecordPayment(ctx, event.PaymentID, event.Amount); err != nil {
        h.logger.Error("failed to record payment", "payment_id", event.PaymentID, "error", err)
        return err
    }
    
    h.logger.Info("handled rent payment event", "payment_id", event.PaymentID)
    return nil
}
```

## 6. Data Architecture

### 6.1 Database Schema Organization
```sql
-- Each module has its own schema
CREATE SCHEMA property_management;
CREATE SCHEMA rental_management;
CREATE SCHEMA financial;
CREATE SCHEMA tax_management;
CREATE SCHEMA shared;

-- Property Module Tables
CREATE TABLE property_management.properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(50) UNIQUE,
    address JSONB NOT NULL,
    owner_id UUID NOT NULL,
    property_type VARCHAR(50) NOT NULL,
    features JSONB,
    status VARCHAR(50) DEFAULT 'available',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID
);

CREATE TABLE property_management.property_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID REFERENCES property_management.properties(id),
    document_type VARCHAR(50) NOT NULL,
    document_number VARCHAR(100),
    file_url TEXT,
    metadata JSONB,
    uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Rental Module Tables
CREATE TABLE rental_management.lease_agreements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL, -- Reference to property module
    tenant_id UUID NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    monthly_rent DECIMAL(10,2) NOT NULL,
    security_deposit DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    contract_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE rental_management.rent_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lease_id UUID REFERENCES rental_management.lease_agreements(id),
    amount DECIMAL(10,2) NOT NULL,
    due_date DATE NOT NULL,
    paid_date DATE,
    payment_method VARCHAR(50),
    status VARCHAR(50) DEFAULT 'pending',
    late_fee DECIMAL(10,2) DEFAULT 0,
    receipt_number VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Cross-module Read Views
CREATE VIEW shared.property_rental_status AS
SELECT 
    p.id as property_id,
    p.address,
    p.owner_id,
    l.id as lease_id,
    l.tenant_id,
    l.status as lease_status,
    l.monthly_rent
FROM property_management.properties p
LEFT JOIN rental_management.lease_agreements l 
    ON p.id = l.property_id AND l.status = 'active';
```

### 6.2 Domain Event Storage
```sql
-- Audit and Event Log
CREATE TABLE shared.domain_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    module_source VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    metadata JSONB,
    user_id UUID,
    occurred_at TIMESTAMP NOT NULL,
    processed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_domain_events_aggregate ON shared.domain_events(aggregate_id, occurred_at DESC);
CREATE INDEX idx_domain_events_type ON shared.domain_events(event_type, occurred_at DESC);
```

## 7. API Design

### 7.1 RESTful API Structure
```yaml
# Property Management APIs
/api/v1/properties:
  get:
    summary: List properties with filters
    parameters: [status, owner_id, type, location]
  post:
    summary: Register new property
    
/api/v1/properties/{id}:
  get:
    summary: Get property details
  put:
    summary: Update property
  delete:
    summary: Archive property

/api/v1/properties/{id}/documents:
  post:
    summary: Upload property document
  get:
    summary: List property documents

# Rental Management APIs
/api/v1/leases:
  post:
    summary: Create lease agreement
  get:
    summary: List leases
    
/api/v1/leases/{id}/payments:
  post:
    summary: Record rent payment
  get:
    summary: Payment history
    
/api/v1/tenants/{id}/portal:
  get:
    summary: Tenant dashboard data
    
# Financial APIs
/api/v1/invoices:
  post:
    summary: Generate invoice
  get:
    summary: List invoices
    
/api/v1/statements/{owner_id}:
  get:
    summary: Owner monthly statement
```

### 7.2 API Response Format
```json
{
  "success": true,
  "data": {
    "id": "prop-123",
    "type": "property",
    "attributes": {
      "address": "123 Main St",
      "status": "available"
    },
    "relationships": {
      "owner": {
        "id": "owner-456",
        "type": "owner"
      }
    }
  },
  "meta": {
    "timestamp": "2024-01-15T10:00:00Z",
    "version": "1.0"
  }
}
```

## 8. Security Architecture

## 8. User Management & Security Architecture

### 8.1 User Onboarding Workflows

#### 8.1.1 Agency Admin Onboarding
```go
// internal/modules/auth/domain/entities.go
type User struct {
    ID          uuid.UUID     `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    Email       string        `json:"email" gorm:"unique;not null"`
    Password    string        `json:"-" gorm:"not null"` // Never include in JSON
    FirstName   string        `json:"first_name"`
    LastName    string        `json:"last_name"`
    PhoneNumber string        `json:"phone_number"`
    Status      UserStatus    `json:"status" gorm:"type:varchar(20);default:'pending'"`
    UserType    UserType      `json:"user_type" gorm:"type:varchar(20);not null"`
    TenantID    uuid.UUID     `json:"tenant_id" gorm:"type:uuid"`
    
    // Onboarding
    OnboardingStep    int           `json:"onboarding_step" gorm:"default:0"`
    OnboardingData    OnboardingData `json:"onboarding_data" gorm:"type:jsonb"`
    EmailVerifiedAt   *time.Time    `json:"email_verified_at"`
    PhoneVerifiedAt   *time.Time    `json:"phone_verified_at"`
    OnboardedAt       *time.Time    `json:"onboarded_at"`
    
    // Security
    LastLoginAt       *time.Time    `json:"last_login_at"`
    PasswordChangedAt time.Time     `json:"password_changed_at"`
    MfaEnabled        bool          `json:"mfa_enabled"`
    MfaSecret         string        `json:"-"`
    
    // Audit
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    CreatedBy uuid.UUID `json:"created_by"`
}

type UserStatus string
const (
    UserStatusPending    UserStatus = "pending"
    UserStatusActive     UserStatus = "active" 
    UserStatusInactive   UserStatus = "inactive"
    UserStatusSuspended  UserStatus = "suspended"
    UserStatusArchived   UserStatus = "archived"
)

type UserType string
const (
    UserTypeAgencyAdmin  UserType = "agency_admin"
    UserTypeAgent        UserType = "agent"
    UserTypeOwner        UserType = "owner"
    UserTypeTenant       UserType = "tenant"
    UserTypePartner      UserType = "partner"
    UserTypeSupport      UserType = "support"
    UserTypeSysAdmin     UserType = "system_admin"
)

type OnboardingData struct {
    CompanyName         string            `json:"company_name,omitempty"`
    BusinessLicense     string            `json:"business_license,omitempty"`
    CompanyAddress      Address           `json:"company_address,omitempty"`
    BankingInfo         BankingInfo       `json:"banking_info,omitempty"`
    PreferredLanguage   string            `json:"preferred_language"`
    TimeZone           string            `json:"timezone"`
    NotificationPrefs   map[string]bool   `json:"notification_prefs"`
    DocumentsUploaded   []string          `json:"documents_uploaded"`
    CompletedSteps     []int             `json:"completed_steps"`
}
```

#### 8.1.2 Onboarding Service Implementation
```go
// internal/modules/auth/application/onboarding_service.go
package application

import (
    "context"
    "time"
    
    "maagi/internal/modules/auth/domain"
    "maagi/internal/shared/kernel"
)

type OnboardingService struct {
    userRepo        domain.UserRepository
    tenantRepo      domain.TenantRepository
    emailService    kernel.EmailService
    smsService      kernel.SMSService
    eventBus        kernel.EventBus
    logger          kernel.Logger
}

// Agency Admin Onboarding Steps:
// 1. Email Registration & Verification
// 2. Basic Profile Setup
// 3. Company Information
// 4. Document Upload (Business License, etc.)
// 5. Banking Information
// 6. Account Review & Activation

func (s *OnboardingService) StartAgencyOnboarding(ctx context.Context, req RegisterAgencyRequest) (*OnboardingResponse, error) {
    // Step 1: Create tenant (agency)
    tenant := &domain.Tenant{
        ID:     uuid.New(),
        Name:   req.CompanyName,
        Type:   domain.TenantTypeAgency,
        Status: domain.TenantStatusPending,
        Settings: domain.TenantSettings{
            DefaultLanguage: req.PreferredLanguage,
            TimeZone:       req.TimeZone,
        },
    }
    
    if err := s.tenantRepo.Create(ctx, tenant); err != nil {
        return nil, err
    }
    
    // Step 2: Create admin user
    hashedPassword, _ := s.hashPassword(req.Password)
    user := &domain.User{
        ID:             uuid.New(),
        Email:          req.Email,
        Password:       hashedPassword,
        FirstName:      req.FirstName,
        LastName:       req.LastName,
        PhoneNumber:    req.PhoneNumber,
        UserType:       domain.UserTypeAgencyAdmin,
        TenantID:       tenant.ID,
        Status:         domain.UserStatusPending,
        OnboardingStep: 1,
        OnboardingData: domain.OnboardingData{
            CompanyName:       req.CompanyName,
            PreferredLanguage: req.PreferredLanguage,
            TimeZone:         req.TimeZone,
            CompletedSteps:   []int{1},
        },
    }
    
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }
    
    // Step 3: Send verification email
    token := s.generateVerificationToken()
    if err := s.emailService.SendVerificationEmail(user.Email, token); err != nil {
        s.logger.Error("failed to send verification email", "user_id", user.ID, "error", err)
    }
    
    // Step 4: Publish onboarding started event
    event := domain.NewOnboardingStartedEvent(user.ID, tenant.ID, domain.UserTypeAgencyAdmin)
    s.eventBus.Publish(ctx, event)
    
    return &OnboardingResponse{
        UserID:      user.ID,
        TenantID:    tenant.ID,
        NextStep:    2,
        Message:     "Please check your email to verify your account",
        RequiredActions: []string{"verify_email"},
    }, nil
}

func (s *OnboardingService) CompleteProfileStep(ctx context.Context, userID uuid.UUID, req ProfileStepRequest) error {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }
    
    // Validate step sequence
    if user.OnboardingStep != 2 || !user.EmailVerifiedAt.Valid {
        return kernel.NewBusinessRuleError("email must be verified before profile setup")
    }
    
    // Update profile data
    user.OnboardingData.CompanyAddress = req.CompanyAddress
    user.OnboardingData.BusinessLicense = req.BusinessLicense
    user.OnboardingData.CompletedSteps = append(user.OnboardingData.CompletedSteps, 2)
    user.OnboardingStep = 3
    
    return s.userRepo.Update(ctx, user)
}

func (s *OnboardingService) CompleteDocumentUpload(ctx context.Context, userID uuid.UUID, documents []string) error {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }
    
    if user.OnboardingStep != 3 {
        return kernel.NewBusinessRuleError("profile setup must be completed first")
    }
    
    // Required documents for agency registration
    requiredDocs := []string{"business_license", "tax_certificate", "insurance_certificate"}
    uploadedDocTypes := make(map[string]bool)
    
    for _, doc := range documents {
        uploadedDocTypes[doc] = true
    }
    
    for _, reqDoc := range requiredDocs {
        if !uploadedDocTypes[reqDoc] {
            return kernel.NewBusinessRuleError(fmt.Sprintf("missing required document: %s", reqDoc))
        }
    }
    
    user.OnboardingData.DocumentsUploaded = documents
    user.OnboardingData.CompletedSteps = append(user.OnboardingData.CompletedSteps, 3)
    user.OnboardingStep = 4
    
    return s.userRepo.Update(ctx, user)
}

func (s *OnboardingService) CompleteBankingStep(ctx context.Context, userID uuid.UUID, bankingInfo BankingInfo) error {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }
    
    if user.OnboardingStep != 4 {
        return kernel.NewBusinessRuleError("document upload must be completed first")
    }
    
    // Validate banking information
    if err := s.validateBankingInfo(bankingInfo); err != nil {
        return err
    }
    
    user.OnboardingData.BankingInfo = bankingInfo
    user.OnboardingData.CompletedSteps = append(user.OnboardingData.CompletedSteps, 4)
    user.OnboardingStep = 5
    user.Status = domain.UserStatusPending // Ready for admin review
    
    if err := s.userRepo.Update(ctx, user); err != nil {
        return err
    }
    
    // Notify admins for review
    event := domain.NewOnboardingReviewRequiredEvent(user.ID, user.TenantID)
    return s.eventBus.Publish(ctx, event)
}

func (s *OnboardingService) ApproveAgency(ctx context.Context, userID uuid.UUID, approverID uuid.UUID) error {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }
    
    if user.OnboardingStep != 5 {
        return kernel.NewBusinessRuleError("onboarding not ready for approval")
    }
    
    // Activate user and tenant
    user.Status = domain.UserStatusActive
    user.OnboardingStep = 6
    user.OnboardedAt = &time.Time{}
    *user.OnboardedAt = time.Now()
    
    if err := s.userRepo.Update(ctx, user); err != nil {
        return err
    }
    
    // Activate tenant
    tenant, _ := s.tenantRepo.FindByID(ctx, user.TenantID)
    tenant.Status = domain.TenantStatusActive
    tenant.ActivatedAt = user.OnboardedAt
    s.tenantRepo.Update(ctx, tenant)
    
    // Create default roles and permissions
    if err := s.createDefaultRoles(ctx, user.TenantID); err != nil {
        s.logger.Error("failed to create default roles", "tenant_id", user.TenantID, "error", err)
    }
    
    // Assign admin role
    if err := s.assignRole(ctx, userID, "agency_admin"); err != nil {
        s.logger.Error("failed to assign admin role", "user_id", userID, "error", err)
    }
    
    // Send welcome email
    s.emailService.SendWelcomeEmail(user.Email, user.FirstName)
    
    // Publish onboarding completed event
    event := domain.NewOnboardingCompletedEvent(userID, user.TenantID, approverID)
    return s.eventBus.Publish(ctx, event)
}
```

#### 8.1.3 Owner Onboarding Workflow
```go
func (s *OnboardingService) StartOwnerOnboarding(ctx context.Context, agencyID uuid.UUID, req RegisterOwnerRequest) (*OnboardingResponse, error) {
    // Owner onboarding is simpler:
    // 1. Basic Profile Setup
    // 2. Identity Verification
    // 3. Property Information (optional)
    // 4. Banking Information
    // 5. Management Agreement
    
    user := &domain.User{
        ID:             uuid.New(),
        Email:          req.Email,
        FirstName:      req.FirstName,
        LastName:       req.LastName,
        PhoneNumber:    req.PhoneNumber,
        UserType:       domain.UserTypeOwner,
        TenantID:       agencyID, // Owner belongs to agency tenant
        Status:         domain.UserStatusPending,
        OnboardingStep: 1,
    }
    
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }
    
    // Send SMS verification for phone number
    code := s.generateSMSCode()
    if err := s.smsService.SendVerificationSMS(user.PhoneNumber, code); err != nil {
        s.logger.Error("failed to send SMS verification", "user_id", user.ID, "error", err)
    }
    
    return &OnboardingResponse{
        UserID:          user.ID,
        NextStep:        2,
        Message:         "Please verify your phone number",
        RequiredActions: []string{"verify_phone"},
    }, nil
}
```

### 8.2 Authentication & Authorization System

> **⚠️ Superseded (authorization).** The authoritative reference for MAAGI's authorization model —
> RBAC slug permissions, Casbin enforcement (default-on), persona narrowing, tenant isolation, and the
> current/target design — is [`authorization.md`](./authorization.md). The authorization content in §8.2–8.5
> below is retained for historical context only and may be out of date.

#### 8.2.1 JWT Authentication
```go
// internal/shared/infrastructure/auth/jwt.go
package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
    secretKey     []byte
    tokenExpiry   time.Duration
    refreshExpiry time.Duration
}

type Claims struct {
    UserID     string                 `json:"user_id"`
    TenantID   string                 `json:"tenant_id"`
    UserType   string                 `json:"user_type"`
    Roles      []string               `json:"roles"`
    Permissions map[string][]string    `json:"permissions"`
    SessionID  string                 `json:"session_id"`
    jwt.RegisteredClaims
}

func (j *JWTManager) GenerateTokenPair(user *domain.User, roles []domain.Role) (*TokenPair, error) {
    // Create access token
    accessClaims := &Claims{
        UserID:      user.ID.String(),
        TenantID:    user.TenantID.String(),
        UserType:    string(user.UserType),
        Roles:       extractRoleNames(roles),
        Permissions: extractPermissions(roles),
        SessionID:   uuid.New().String(),
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.tokenExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "maggi-api",
        },
    }
    
    accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
    accessTokenString, err := accessToken.SignedString(j.secretKey)
    if err != nil {
        return nil, err
    }
    
    // Create refresh token
    refreshClaims := &Claims{
        UserID:    user.ID.String(),
        TenantID:  user.TenantID.String(),
        SessionID: accessClaims.SessionID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "maggi-api",
        },
    }
    
    refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
    refreshTokenString, err := refreshToken.SignedString(j.secretKey)
    if err != nil {
        return nil, err
    }
    
    return &TokenPair{
        AccessToken:  accessTokenString,
        RefreshToken: refreshTokenString,
        ExpiresIn:    int(j.tokenExpiry.Seconds()),
    }, nil
}
```

### 8.3 Policy-Based Access Control (PBAC) with RBAC

#### 8.3.1 RBAC Domain Model
```go
// internal/modules/auth/domain/rbac.go
package domain

type Role struct {
    ID          uuid.UUID     `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    Name        string        `json:"name" gorm:"unique;not null"` // e.g., "agency_admin", "agent", "owner"
    DisplayName string        `json:"display_name"`
    Description string        `json:"description"`
    TenantID    *uuid.UUID    `json:"tenant_id" gorm:"type:uuid"` // null for system roles
    IsSystem    bool          `json:"is_system" gorm:"default:false"`
    CreatedAt   time.Time     `json:"created_at"`
    UpdatedAt   time.Time     `json:"updated_at"`
    
    // Relationships
    Permissions []Permission  `json:"permissions" gorm:"many2many:role_permissions"`
    Users       []User        `json:"users" gorm:"many2many:user_roles"`
}

type Permission struct {
    ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    Name        string    `json:"name" gorm:"unique;not null"` // e.g., "property:create", "rent:collect"
    Resource    string    `json:"resource"`    // e.g., "property", "lease", "payment"
    Action      string    `json:"action"`      // e.g., "create", "read", "update", "delete"
    Scope       string    `json:"scope"`       // e.g., "own", "tenant", "all"
    Description string    `json:"description"`
    IsSystem    bool      `json:"is_system" gorm:"default:false"`
    CreatedAt   time.Time `json:"created_at"`
    
    // Relationships
    Roles []Role `json:"roles" gorm:"many2many:role_permissions"`
}

type Policy struct {
    ID          uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    Name        string         `json:"name" gorm:"unique;not null"`
    Description string         `json:"description"`
    Resource    string         `json:"resource"`
    TenantID    *uuid.UUID     `json:"tenant_id" gorm:"type:uuid"`
    Rules       []PolicyRule   `json:"rules" gorm:"type:jsonb"`
    IsActive    bool           `json:"is_active" gorm:"default:true"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
}

type PolicyRule struct {
    Effect     string                 `json:"effect"`     // "allow" or "deny"
    Actions    []string               `json:"actions"`    // ["create", "read"]
    Resources  []string               `json:"resources"`  // ["property/*", "property/123"]
    Conditions map[string]interface{} `json:"conditions"` // {"owner_id": "${user.id}"}
}

// User-Role associations
type UserRole struct {
    UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;primary_key"`
    RoleID    uuid.UUID `json:"role_id" gorm:"type:uuid;primary_key"`
    TenantID  uuid.UUID `json:"tenant_id" gorm:"type:uuid;not null"`
    GrantedBy uuid.UUID `json:"granted_by" gorm:"type:uuid"`
    GrantedAt time.Time `json:"granted_at"`
    ExpiresAt *time.Time `json:"expires_at"`
}
```

#### 8.3.2 Authorization Service Implementation
```go
// internal/modules/auth/application/authorization_service.go
package application

import (
    "context"
    "fmt"
    "strings"
    
    "maagi/internal/modules/auth/domain"
    "maagi/internal/shared/kernel"
)

type AuthorizationService struct {
    roleRepo       domain.RoleRepository
    permissionRepo domain.PermissionRepository
    policyRepo     domain.PolicyRepository
    logger         kernel.Logger
}

type AuthorizationRequest struct {
    UserID    uuid.UUID
    TenantID  uuid.UUID
    Resource  string  // e.g., "property", "property/123"
    Action    string  // e.g., "create", "read", "update"
    Context   map[string]interface{} // Additional context for policy evaluation
}

type AuthorizationResult struct {
    Allowed   bool
    Reason    string
    AppliedPolicies []string
}

func (s *AuthorizationService) Authorize(ctx context.Context, req AuthorizationRequest) (*AuthorizationResult, error) {
    // Step 1: Get user roles and permissions
    roles, err := s.roleRepo.FindByUserID(ctx, req.UserID, req.TenantID)
    if err != nil {
        return &AuthorizationResult{Allowed: false, Reason: "failed to fetch user roles"}, err
    }
    
    // Step 2: Check RBAC permissions first
    if allowed := s.checkRBACPermissions(roles, req.Resource, req.Action); allowed {
        return &AuthorizationResult{
            Allowed: true,
            Reason:  "granted via RBAC permissions",
        }, nil
    }
    
    // Step 3: Evaluate custom policies
    policies, err := s.policyRepo.FindByResource(ctx, req.Resource, req.TenantID)
    if err != nil {
        return &AuthorizationResult{Allowed: false, Reason: "failed to fetch policies"}, err
    }
    
    return s.evaluatePolicies(req, policies)
}

func (s *AuthorizationService) checkRBACPermissions(roles []domain.Role, resource, action string) bool {
    for _, role := range roles {
        for _, permission := range role.Permissions {
            if s.matchesPermission(permission, resource, action) {
                return true
            }
        }
    }
    return false
}

func (s *AuthorizationService) matchesPermission(permission domain.Permission, resource, action string) bool {
    // Check action match
    if permission.Action != "*" && permission.Action != action {
        return false
    }
    
    // Check resource match (supports wildcards)
    if permission.Resource == "*" {
        return true
    }
    
    // Extract resource type from resource string (e.g., "property" from "property/123")
    resourceType := strings.Split(resource, "/")[0]
    
    return permission.Resource == resourceType || permission.Resource == resource
}

func (s *AuthorizationService) evaluatePolicies(req AuthorizationRequest, policies []domain.Policy) (*AuthorizationResult, error) {
    allowPolicies := []string{}
    denyPolicies := []string{}
    
    for _, policy := range policies {
        if !policy.IsActive {
            continue
        }
        
        for _, rule := range policy.Rules {
            if s.evaluateRule(rule, req) {
                if rule.Effect == "allow" {
                    allowPolicies = append(allowPolicies, policy.Name)
                } else if rule.Effect == "deny" {
                    denyPolicies = append(denyPolicies, policy.Name)
                }
            }
        }
    }
    
    // Deny takes precedence over allow
    if len(denyPolicies) > 0 {
        return &AuthorizationResult{
            Allowed:         false,
            Reason:          fmt.Sprintf("denied by policies: %s", strings.Join(denyPolicies, ", ")),
            AppliedPolicies: denyPolicies,
        }, nil
    }
    
    if len(allowPolicies) > 0 {
        return &AuthorizationResult{
            Allowed:         true,
            Reason:          fmt.Sprintf("allowed by policies: %s", strings.Join(allowPolicies, ", ")),
            AppliedPolicies: allowPolicies,
        }, nil
    }
    
    return &AuthorizationResult{
        Allowed: false,
        Reason:  "no matching policies found",
    }, nil
}

func (s *AuthorizationService) evaluateRule(rule domain.PolicyRule, req AuthorizationRequest) bool {
    // Check if action matches
    actionMatches := false
    for _, action := range rule.Actions {
        if action == "*" || action == req.Action {
            actionMatches = true
            break
        }
    }
    if !actionMatches {
        return false
    }
    
    // Check if resource matches
    resourceMatches := false
    for _, resource := range rule.Resources {
        if s.matchesResource(resource, req.Resource) {
            resourceMatches = true
            break
        }
    }
    if !resourceMatches {
        return false
    }
    
    // Evaluate conditions
    return s.evaluateConditions(rule.Conditions, req)
}

func (s *AuthorizationService) evaluateConditions(conditions map[string]interface{}, req AuthorizationRequest) bool {
    for key, expectedValue := range conditions {
        actualValue := s.getContextValue(key, req)
        if actualValue != expectedValue {
            return false
        }
    }
    return true
}

func (s *AuthorizationService) getContextValue(key string, req AuthorizationRequest) interface{} {
    // Handle special context variables
    switch key {
    case "${user.id}":
        return req.UserID.String()
    case "${tenant.id}":
        return req.TenantID.String()
    default:
        if req.Context != nil {
            return req.Context[key]
        }
        return nil
    }
}

// Pre-defined system roles and permissions
func (s *AuthorizationService) CreateDefaultRoles(ctx context.Context, tenantID uuid.UUID) error {
    roles := []domain.Role{
        {
            Name:        "agency_admin",
            DisplayName: "Agency Administrator",
            Description: "Full access to agency operations",
            TenantID:    &tenantID,
            IsSystem:    false,
        },
        {
            Name:        "agent",
            DisplayName: "Real Estate Agent",
            Description: "Manage properties and clients",
            TenantID:    &tenantID,
            IsSystem:    false,
        },
        {
            Name:        "owner",
            DisplayName: "Property Owner",
            Description: "Manage own properties and view reports",
            TenantID:    &tenantID,
            IsSystem:    false,
        },
        {
            Name:        "tenant",
            DisplayName: "Tenant",
            Description: "Access to tenant portal and payments",
            TenantID:    &tenantID,
            IsSystem:    false,
        },
    }
    
    permissions := s.createDefaultPermissions()
    
    // Create roles with their permissions
    for i, role := range roles {
        role.ID = uuid.New()
        role.Permissions = s.getPermissionsForRole(role.Name, permissions)
        
        if err := s.roleRepo.Create(ctx, &roles[i]); err != nil {
            return err
        }
    }
    
    return nil
}

func (s *AuthorizationService) createDefaultPermissions() []domain.Permission {
    return []domain.Permission{
        // Property permissions
        {Name: "property:create", Resource: "property", Action: "create", Scope: "tenant"},
        {Name: "property:read", Resource: "property", Action: "read", Scope: "tenant"},
        {Name: "property:update", Resource: "property", Action: "update", Scope: "tenant"},
        {Name: "property:delete", Resource: "property", Action: "delete", Scope: "tenant"},
        {Name: "property:read_own", Resource: "property", Action: "read", Scope: "own"},
        
        // Lease permissions
        {Name: "lease:create", Resource: "lease", Action: "create", Scope: "tenant"},
        {Name: "lease:read", Resource: "lease", Action: "read", Scope: "tenant"},
        {Name: "lease:update", Resource: "lease", Action: "update", Scope: "tenant"},
        {Name: "lease:read_own", Resource: "lease", Action: "read", Scope: "own"},
        
        // Payment permissions
        {Name: "payment:create", Resource: "payment", Action: "create", Scope: "tenant"},
        {Name: "payment:read", Resource: "payment", Action: "read", Scope: "tenant"},
        {Name: "payment:read_own", Resource: "payment", Action: "read", Scope: "own"},
        
        // Report permissions
        {Name: "report:read", Resource: "report", Action: "read", Scope: "tenant"},
        {Name: "report:financial", Resource: "report", Action: "read", Scope: "own"},
        
        // User management permissions
        {Name: "user:create", Resource: "user", Action: "create", Scope: "tenant"},
        {Name: "user:read", Resource: "user", Action: "read", Scope: "tenant"},
        {Name: "user:update", Resource: "user", Action: "update", Scope: "tenant"},
        {Name: "user:delete", Resource: "user", Action: "delete", Scope: "tenant"},
    }
}

func (s *AuthorizationService) getPermissionsForRole(roleName string, permissions []domain.Permission) []domain.Permission {
    rolePermissions := make(map[string][]string)
    
    // Define permissions for each role
    rolePermissions["agency_admin"] = []string{
        "property:create", "property:read", "property:update", "property:delete",
        "lease:create", "lease:read", "lease:update",
        "payment:create", "payment:read",
        "report:read",
        "user:create", "user:read", "user:update", "user:delete",
    }
    
    rolePermissions["agent"] = []string{
        "property:create", "property:read", "property:update",
        "lease:create", "lease:read", "lease:update",
        "payment:read",
        "report:read",
    }
    
    rolePermissions["owner"] = []string{
        "property:read_own",
        "lease:read_own",
        "payment:read_own",
        "report:financial",
    }
    
    rolePermissions["tenant"] = []string{
        "lease:read_own",
        "payment:read_own",
        "payment:create", // For rent payments
    }
    
    permissionNames := rolePermissions[roleName]
    if permissionNames == nil {
        return []domain.Permission{}
    }
    
    result := []domain.Permission{}
    for _, permission := range permissions {
        for _, name := range permissionNames {
            if permission.Name == name {
                result = append(result, permission)
                break
            }
        }
    }
    
    return result
}
```

#### 8.3.3 Authorization Middleware
```go
// internal/shared/infrastructure/auth/middleware.go
package auth

import (
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/auth/application"
)

type AuthorizationMiddleware struct {
    authService *application.AuthorizationService
}

func NewAuthorizationMiddleware(authService *application.AuthorizationService) *AuthorizationMiddleware {
    return &AuthorizationMiddleware{
        authService: authService,
    }
}

// RequirePermission creates middleware that checks for specific permission
func (m *AuthorizationMiddleware) RequirePermission(resource, action string) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
            c.Abort()
            return
        }
        
        userClaims := claims.(*Claims)
        userID, _ := uuid.Parse(userClaims.UserID)
        tenantID, _ := uuid.Parse(userClaims.TenantID)
        
        // Extract resource ID from URL if present
        resourceWithID := resource
        if id := c.Param("id"); id != "" {
            resourceWithID = resource + "/" + id
        }
        
        // Prepare authorization request
        authReq := application.AuthorizationRequest{
            UserID:   userID,
            TenantID: tenantID,
            Resource: resourceWithID,
            Action:   action,
            Context: map[string]interface{}{
                "user_type": userClaims.UserType,
                "method":    c.Request.Method,
                "path":      c.Request.URL.Path,
            },
        }
        
        // For owner-scoped resources, add owner context
        if strings.Contains(c.Request.URL.Path, "/owner/") || userClaims.UserType == "owner" {
            authReq.Context["owner_id"] = userClaims.UserID
        }
        
        result, err := m.authService.Authorize(c.Request.Context(), authReq)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "authorization check failed"})
            c.Abort()
            return
        }
        
        if !result.Allowed {
            c.JSON(http.StatusForbidden, gin.H{
                "error":  "insufficient permissions",
                "reason": result.Reason,
            })
            c.Abort()
            return
        }
        
        // Add authorization context for use in handlers
        c.Set("authorization_result", result)
        c.Next()
    }
}

// RequireRole creates middleware that checks for specific role
func (m *AuthorizationMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
            c.Abort()
            return
        }
        
        userClaims := claims.(*Claims)
        
        hasRole := false
        for _, userRole := range userClaims.Roles {
            for _, requiredRole := range roles {
                if userRole == requiredRole {
                    hasRole = true
                    break
                }
            }
            if hasRole {
                break
            }
        }
        
        if !hasRole {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "insufficient role permissions",
                "required_roles": roles,
                "user_roles": userClaims.Roles,
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// OwnerOnly restricts access to resource owners
func (m *AuthorizationMiddleware) OwnerOnly() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
            c.Abort()
            return
        }
        
        userClaims := claims.(*Claims)
        resourceOwnerID := c.Param("owner_id")
        
        // Allow if user is the owner or has admin privileges
        if userClaims.UserID != resourceOwnerID && !contains(userClaims.Roles, "agency_admin") {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "access denied - resource owner only",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

func contains(slice []string, item string) bool {
    for _, s := range slice {
        if s == item {
            return true
        }
    }
    return false
}
```

#### 8.3.4 Usage Examples in Controllers
```go
// Property controller with authorization
func SetupPropertyRoutes(router *gin.RouterGroup, handler *PropertyHandler, authMw *AuthorizationMiddleware) {
    properties := router.Group("/properties")
    
    // Create property - requires create permission
    properties.POST("", 
        authMw.RequirePermission("property", "create"), 
        handler.CreateProperty)
    
    // List properties - requires read permission  
    properties.GET("", 
        authMw.RequirePermission("property", "read"), 
        handler.ListProperties)
    
    // Get specific property - requires read permission on that property
    properties.GET("/:id", 
        authMw.RequirePermission("property", "read"), 
        handler.GetProperty)
    
    // Update property - requires update permission
    properties.PUT("/:id", 
        authMw.RequirePermission("property", "update"), 
        handler.UpdateProperty)
    
    // Delete property - requires admin role
    properties.DELETE("/:id", 
        authMw.RequireRole("agency_admin"), 
        handler.DeleteProperty)
}

// Owner-specific routes
func SetupOwnerRoutes(router *gin.RouterGroup, handler *OwnerHandler, authMw *AuthorizationMiddleware) {
    owners := router.Group("/owners")
    
    // Owner can only access their own data
    owners.GET("/:owner_id/properties", 
        authMw.OwnerOnly(), 
        handler.GetOwnerProperties)
    
    owners.GET("/:owner_id/statements", 
        authMw.OwnerOnly(), 
        handler.GetOwnerStatements)
}
```

### 8.4 Data Security
- **Encryption at Rest**: Database encryption
- **Encryption in Transit**: HTTPS/TLS 1.3
- **PII Protection**: Sensitive data encryption
- **Audit Trail**: All data modifications logged
- **GDPR Compliance**: Data anonymization capabilities
- **Multi-factor Authentication**: TOTP support for admin users
- **Session Management**: Redis-backed sessions with timeout
- **Rate Limiting**: API throttling per user/IP

## 8.5. Authentication & Authorization API

This section documents the REST API endpoints for authentication and authorization operations.

### 8.5.1 Authentication Endpoints

#### User Registration & Login
```go
// POST /api/v1/auth/register/agency
// Register new agency (public endpoint)
type AgencyRegistrationRequest struct {
    CompanyName     string `json:"company_name" validate:"required,min=2,max=100"`
    AdminEmail      string `json:"admin_email" validate:"required,email"`
    AdminFirstName  string `json:"admin_first_name" validate:"required,min=2"`
    AdminLastName   string `json:"admin_last_name" validate:"required,min=2"`
    Phone           string `json:"phone" validate:"required"`
    Country         string `json:"country" validate:"required"`
    BusinessLicense string `json:"business_license"`
}

// POST /api/v1/auth/login
// Authenticate user and receive JWT tokens
type LoginRequest struct {
    Email      string `json:"email" validate:"required,email"`
    Password   string `json:"password" validate:"required,min=6"`
    RememberMe bool   `json:"remember_me"`
}

type LoginResponse struct {
    AccessToken       string    `json:"access_token"`
    RefreshToken      string    `json:"refresh_token"`
    TokenType         string    `json:"token_type"` // "Bearer"
    ExpiresIn         int64     `json:"expires_in"` // seconds
    RefreshExpiresIn  int64     `json:"refresh_expires_in"`
    User              UserProfile `json:"user"`
}

// POST /api/v1/auth/refresh
// Refresh access token using refresh token
type RefreshRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// POST /api/v1/auth/logout
// Invalidate current session and tokens (requires auth)
```

### 8.5.2 Authorization Check Endpoints

#### Permission Verification
```go
// POST /api/v1/auth/check
// Check if user has permission for specific action
type AuthorizationCheckRequest struct {
    Resource   string                 `json:"resource" validate:"required"`   // "property"
    ResourceID *string                `json:"resource_id,omitempty"`         // UUID for ownership checks
    Action     string                 `json:"action" validate:"required"`    // "create", "read", "update", "delete"
    Context    map[string]interface{} `json:"context,omitempty"`             // Additional context for policies
}

type AuthorizationCheckResponse struct {
    Allowed            bool     `json:"allowed"`
    Reason             string   `json:"reason"`
    AuthorizationType  string   `json:"authorization_type"`  // "rbac", "pbac", "ownership"
    AppliedPolicies    []string `json:"applied_policies,omitempty"`
    RequiredPermission string   `json:"required_permission"`
    UserRoles          []string `json:"user_roles"`
}

// GET /api/v1/auth/permissions
// Get all permissions for authenticated user
type UserPermissionsResponse struct {
    UserID               string              `json:"user_id"`
    TenantID             string              `json:"tenant_id"`
    Roles                []RoleInfo          `json:"roles"`
    Permissions          map[string][]string `json:"permissions"`          // Direct RBAC permissions
    EffectivePermissions []string            `json:"effective_permissions"` // All permissions including PBAC
    Policies             []PolicyInfo        `json:"policies"`
}
```

### 8.5.3 User Management Endpoints

#### User Profile & Role Management
```go
// GET /api/v1/users/profile
// Get current user profile
// Requires: Authentication

// PUT /api/v1/users/profile
// Update current user profile
// Requires: Authentication

// POST /api/v1/users
// Create new user in agency
// Requires: user:create permission (agency_admin only)
type CreateUserRequest struct {
    Email     string   `json:"email" validate:"required,email"`
    FirstName string   `json:"first_name" validate:"required"`
    LastName  string   `json:"last_name" validate:"required"`
    Phone     string   `json:"phone"`
    Roles     []string `json:"roles" validate:"required,min=1"`
    SendInvite bool    `json:"send_invite"` // Send invitation email
}

// PUT /api/v1/users/{id}/roles
// Update user roles
// Requires: user:update permission + same tenant
type UpdateUserRolesRequest struct {
    Roles []string `json:"roles" validate:"required"`
}

// POST /api/v1/users/{id}/deactivate
// Deactivate user account
// Requires: user:delete permission + same tenant

// POST /api/v1/users/{id}/activate
// Reactivate user account
// Requires: user:update permission + same tenant
```

### 8.5.4 JWT Token Structure

#### JWT Claims
```go
type JWTClaims struct {
    UserID      string              `json:"user_id"`
    TenantID    string              `json:"tenant_id"`
    Email       string              `json:"email"`
    Roles       []string            `json:"roles"`
    Permissions map[string][]string `json:"permissions"`
    SessionID   string              `json:"session_id"`
    TokenType   string              `json:"token_type"` // "access" or "refresh"
    
    // Standard JWT claims
    jwt.RegisteredClaims
}

// JWT Header Example
{
  "alg": "HS256",
  "typ": "JWT"
}

// JWT Payload Example
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "email": "admin@agency.com",
  "roles": ["agency_admin"],
  "permissions": {
    "property": ["create", "read", "update", "delete"],
    "lease": ["create", "read", "update"],
    "user": ["create", "read", "update"]
  },
  "session_id": "sess_550e8400-e29b-41d4-a716-446655440002",
  "token_type": "access",
  "iss": "maggi-api",
  "aud": "maggi-client",
  "exp": 1640995200,
  "iat": 1640991600,
  "jti": "jwt_550e8400-e29b-41d4-a716-446655440003"
}
```

### 8.5.5 Authorization Headers & Error Responses

#### Request Headers
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
X-Tenant-ID: 550e8400-e29b-41d4-a716-446655440001  // Optional override
```

#### Error Response Format
```go
type ErrorResponse struct {
    Error   string                 `json:"error"`
    Message string                 `json:"message"`
    Details map[string]interface{} `json:"details,omitempty"`
}

// 401 Unauthorized Examples
{
  "error": "unauthorized",
  "message": "Authentication required",
  "details": {
    "reason": "missing_token"
  }
}

{
  "error": "unauthorized", 
  "message": "Token has expired",
  "details": {
    "reason": "token_expired",
    "expired_at": "2024-01-01T12:00:00Z"
  }
}

// 403 Forbidden Examples
{
  "error": "forbidden",
  "message": "Insufficient permissions for this resource",
  "details": {
    "authorization_type": "rbac",
    "required_permission": "property:delete",
    "user_roles": ["agent"],
    "reason": "User role 'agent' does not have 'delete' permission on 'property' resource"
  }
}

{
  "error": "forbidden",
  "message": "Cross-tenant access not allowed",
  "details": {
    "authorization_type": "tenant_scope",
    "user_tenant_id": "tenant-123",
    "resource_tenant_id": "tenant-456",
    "reason": "Cannot access resources from different tenant"
  }
}
```

### 8.5.6 Role-Based Permission Matrix

#### Default Role Permissions
```go
var DefaultRolePermissions = map[string][]string{
    "agency_admin": {
        // User management
        "user:create", "user:read", "user:update", "user:delete",
        // Property management
        "property:create", "property:read", "property:update", "property:delete",
        // Lease management
        "lease:create", "lease:read", "lease:update", "lease:delete",
        // Financial operations
        "payment:create", "payment:read", "payment:update",
        "statement:read", "statement:generate",
        // Tax management
        "tax:create", "tax:read", "tax:update",
        // Maintenance
        "maintenance:read", "maintenance:update", "maintenance:assign",
        // Reporting
        "report:read", "report:generate",
    },
    
    "agent": {
        // Property management
        "property:create", "property:read", "property:update",
        // Lease management  
        "lease:create", "lease:read", "lease:update",
        // Limited financial access
        "payment:read",
        // Maintenance
        "maintenance:create", "maintenance:read", "maintenance:update",
    },
    
    "owner": {
        // Own properties only
        "property:read_own",
        "lease:read_own",
        "payment:read_own",
        "statement:read_own",
        "tax:read_own",
        "maintenance:read_own",
        "report:read_own",
    },
    
    "tenant": {
        // Own lease only
        "lease:read_own",
        "payment:read_own", "payment:create", // Can make payments
        "maintenance:create", "maintenance:read_own",
    },
}
```

### 8.5.7 Implementation Example

#### Authorization Middleware Usage
```go
// Property routes with authorization
func SetupPropertyRoutes(router *gin.RouterGroup, handler *PropertyHandler, authMw *auth.AuthorizationMiddleware) {
    properties := router.Group("/properties")
    
    // List all properties - requires read permission
    properties.GET("/", authMw.RequirePermission("property", "read"), handler.ListProperties)
    
    // Create property - requires create permission  
    properties.POST("/", authMw.RequirePermission("property", "create"), handler.CreateProperty)
    
    // Get property by ID - requires read permission + ownership check
    properties.GET("/:id", authMw.RequirePermission("property", "read"), handler.GetProperty)
    
    // Update property - requires update permission + ownership check
    properties.PUT("/:id", authMw.RequirePermission("property", "update"), handler.UpdateProperty)
    
    // Delete property - requires delete permission + ownership check  
    properties.DELETE("/:id", authMw.RequirePermission("property", "delete"), handler.DeleteProperty)
}

// Owner-only routes
func SetupOwnerRoutes(router *gin.RouterGroup, handler *OwnerHandler, authMw *auth.AuthorizationMiddleware) {
    owners := router.Group("/owners")
    
    // Owner can only access their own data
    owners.GET("/properties", authMw.OwnerOnly(), handler.GetOwnerProperties)
    owners.GET("/statements", authMw.OwnerOnly(), handler.GetOwnerStatements) 
    owners.GET("/payments", authMw.OwnerOnly(), handler.GetOwnerPayments)
}
```

This comprehensive API documentation provides developers with complete guidance for implementing authentication and authorization in the MAGGI Real Estate Management System.

## 9. Background Jobs & Async Processing

### 9.1 Job Queue Architecture
```go
// internal/shared/infrastructure/jobs/worker.go
package jobs

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
    "go.uber.org/zap"
)

type JobProcessor interface {
    Process(ctx context.Context, job Job) error
}

type Job struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    Queue       string                 `json:"queue"`
    Data        map[string]interface{} `json:"data"`
    Attempts    int                    `json:"attempts"`
    MaxAttempts int                    `json:"max_attempts"`
    CreatedAt   time.Time              `json:"created_at"`
    ProcessedAt *time.Time             `json:"processed_at,omitempty"`
}

type WorkerManager struct {
    nc         *nats.Conn
    js         nats.JetStreamContext
    processors map[string]JobProcessor
    logger     *zap.Logger
}

func NewWorkerManager(nc *nats.Conn, js nats.JetStreamContext, logger *zap.Logger) *WorkerManager {
    return &WorkerManager{
        nc:         nc,
        js:         js,
        processors: make(map[string]JobProcessor),
        logger:     logger,
    }
}

// Register job processor
func (w *WorkerManager) RegisterProcessor(jobType string, processor JobProcessor) {
    w.processors[jobType] = processor
}

// Start workers for different job queues
func (w *WorkerManager) StartWorkers(ctx context.Context) error {
    queues := []string{"rent-collection", "notifications", "reports"}
    
    for _, queue := range queues {
        if err := w.startQueueWorker(ctx, queue); err != nil {
            return fmt.Errorf("failed to start worker for queue %s: %w", queue, err)
        }
    }
    
    return nil
}

func (w *WorkerManager) startQueueWorker(ctx context.Context, queue string) error {
    subject := fmt.Sprintf("jobs.%s", queue)
    
    sub, err := w.js.PullSubscribe(subject, fmt.Sprintf("%s-worker", queue), nats.ManualAck())
    if err != nil {
        return fmt.Errorf("failed to subscribe to %s: %w", subject, err)
    }
    
    // Start worker goroutines
    for i := 0; i < 3; i++ { // 3 workers per queue
        go w.processJobs(ctx, sub, queue)
    }
    
    return nil
}

func (w *WorkerManager) processJobs(ctx context.Context, sub *nats.Subscription, queue string) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            msgs, err := sub.Fetch(1, nats.MaxWait(5*time.Second))
            if err != nil {
                if err == nats.ErrTimeout {
                    continue
                }
                w.logger.Error("Failed to fetch job", zap.Error(err))
                continue
            }
            
            for _, msg := range msgs {
                w.handleJob(ctx, msg)
            }
        }
    }
}

func (w *WorkerManager) handleJob(ctx context.Context, msg *nats.Msg) {
    var job Job
    if err := json.Unmarshal(msg.Data, &job); err != nil {
        w.logger.Error("Failed to unmarshal job", zap.Error(err))
        msg.Nak()
        return
    }
    
    processor, exists := w.processors[job.Type]
    if !exists {
        w.logger.Error("No processor found for job type", zap.String("type", job.Type))
        msg.Nak()
        return
    }
    
    w.logger.Info("Processing job", 
        zap.String("id", job.ID), 
        zap.String("type", job.Type))
    
    if err := processor.Process(ctx, job); err != nil {
        w.logger.Error("Job processing failed", 
            zap.String("id", job.ID), 
            zap.Error(err))
        
        job.Attempts++
        if job.Attempts < job.MaxAttempts {
            // Retry job with exponential backoff
            w.retryJob(job, time.Duration(job.Attempts)*time.Minute)
        }
        msg.Nak()
        return
    }
    
    w.logger.Info("Job completed successfully", zap.String("id", job.ID))
    msg.Ack()
}

// Rent Collection Job Processor
type RentCollectionProcessor struct {
    leaseService   application.LeaseService
    invoiceService application.InvoiceService
    logger         *zap.Logger
}

func NewRentCollectionProcessor(
    leaseService application.LeaseService,
    invoiceService application.InvoiceService,
    logger *zap.Logger,
) *RentCollectionProcessor {
    return &RentCollectionProcessor{
        leaseService:   leaseService,
        invoiceService: invoiceService,
        logger:         logger,
    }
}

func (r *RentCollectionProcessor) Process(ctx context.Context, job Job) error {
    switch job.Type {
    case "generate-invoices":
        return r.handleInvoiceGeneration(ctx, job)
    case "send-reminders":
        return r.handlePaymentReminders(ctx, job)
    default:
        return fmt.Errorf("unknown job type: %s", job.Type)
    }
}

func (r *RentCollectionProcessor) handleInvoiceGeneration(ctx context.Context, job Job) error {
    month := int(job.Data["month"].(float64))
    year := int(job.Data["year"].(float64))
    
    // Get all active leases
    leases, err := r.leaseService.GetActiveLeases(ctx)
    if err != nil {
        return fmt.Errorf("failed to get active leases: %w", err)
    }
    
    processedCount := 0
    for _, lease := range leases {
        if err := r.invoiceService.GenerateMonthlyInvoice(ctx, lease, month, year); err != nil {
            r.logger.Error("Failed to generate invoice", 
                zap.String("lease_id", lease.ID.String()), 
                zap.Error(err))
            continue
        }
        processedCount++
    }
    
    r.logger.Info("Invoice generation completed", 
        zap.Int("total_leases", len(leases)),
        zap.Int("processed", processedCount))
    
    return nil
}

func (r *RentCollectionProcessor) handlePaymentReminders(ctx context.Context, job Job) error {
    overduePayments, err := r.paymentService.GetOverduePayments(ctx)
    if err != nil {
        return fmt.Errorf("failed to get overdue payments: %w", err)
    }
    
    for _, payment := range overduePayments {
        if err := r.notificationService.SendPaymentReminder(ctx, payment); err != nil {
            r.logger.Error("Failed to send reminder", 
                zap.String("payment_id", payment.ID.String()), 
                zap.Error(err))
        }
    }
    
    return nil
}
}
```

### 9.2 Scheduled Tasks
```go
// internal/shared/infrastructure/scheduler/scheduler.go
package scheduler

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/robfig/cron/v3"
    "github.com/nats-io/nats.go"
    "go.uber.org/zap"
)

type JobScheduler struct {
    cron   *cron.Cron
    nc     *nats.Conn
    js     nats.JetStreamContext
    logger *zap.Logger
}

func NewJobScheduler(nc *nats.Conn, js nats.JetStreamContext, logger *zap.Logger) *JobScheduler {
    cronScheduler := cron.New(cron.WithLocation(time.UTC))
    
    return &JobScheduler{
        cron:   cronScheduler,
        nc:     nc,
        js:     js,
        logger: logger,
    }
}

func (s *JobScheduler) Start(ctx context.Context) error {
    // First day of month - Generate monthly invoices
    _, err := s.cron.AddFunc("0 0 1 * *", func() {
        s.scheduleInvoiceGeneration()
    })
    if err != nil {
        return fmt.Errorf("failed to schedule invoice generation: %w", err)
    }
    
    // Daily at 9 AM - Send payment reminders
    _, err = s.cron.AddFunc("0 9 * * *", func() {
        s.schedulePaymentReminders()
    })
    if err != nil {
        return fmt.Errorf("failed to schedule payment reminders: %w", err)
    }
    
    // 10th of each month - Process owner payouts
    _, err = s.cron.AddFunc("0 0 10 * *", func() {
        s.scheduleOwnerPayouts()
    })
    if err != nil {
        return fmt.Errorf("failed to schedule owner payouts: %w", err)
    }
    
    // Weekly tax reminders - Every Monday at 10 AM
    _, err = s.cron.AddFunc("0 10 * * MON", func() {
        s.scheduleTaxReminders()
    })
    if err != nil {
        return fmt.Errorf("failed to schedule tax reminders: %w", err)
    }
    
    s.cron.Start()
    s.logger.Info("Job scheduler started successfully")
    
    // Wait for context cancellation
    <-ctx.Done()
    s.cron.Stop()
    s.logger.Info("Job scheduler stopped")
    
    return nil
}

func (s *JobScheduler) scheduleInvoiceGeneration() {
    now := time.Now()
    jobData := map[string]interface{}{
        "month": int(now.Month()),
        "year":  now.Year(),
    }
    
    job := Job{
        ID:          fmt.Sprintf("invoice-gen-%d-%d", now.Year(), now.Month()),
        Type:        "generate-invoices",
        Queue:       "rent-collection",
        Data:        jobData,
        MaxAttempts: 3,
        CreatedAt:   now,
    }
    
    if err := s.publishJob("jobs.rent-collection", job); err != nil {
        s.logger.Error("Failed to schedule invoice generation job", zap.Error(err))
    } else {
        s.logger.Info("Invoice generation job scheduled", 
            zap.Int("month", int(now.Month())), 
            zap.Int("year", now.Year()))
    }
}

func (s *JobScheduler) schedulePaymentReminders() {
    job := Job{
        ID:          fmt.Sprintf("payment-reminders-%d", time.Now().Unix()),
        Type:        "send-reminders",
        Queue:       "rent-collection",
        Data:        make(map[string]interface{}),
        MaxAttempts: 2,
        CreatedAt:   time.Now(),
    }
    
    if err := s.publishJob("jobs.rent-collection", job); err != nil {
        s.logger.Error("Failed to schedule payment reminders job", zap.Error(err))
    } else {
        s.logger.Info("Payment reminders job scheduled")
    }
}

func (s *JobScheduler) scheduleOwnerPayouts() {
    now := time.Now()
    job := Job{
        ID:          fmt.Sprintf("owner-payouts-%d-%d", now.Year(), now.Month()),
        Type:        "process-payouts",
        Queue:       "financial",
        Data:        map[string]interface{}{
            "month": int(now.Month()),
            "year":  now.Year(),
        },
        MaxAttempts: 3,
        CreatedAt:   now,
    }
    
    if err := s.publishJob("jobs.financial", job); err != nil {
        s.logger.Error("Failed to schedule owner payouts job", zap.Error(err))
    } else {
        s.logger.Info("Owner payouts job scheduled", 
            zap.Int("month", int(now.Month())), 
            zap.Int("year", now.Year()))
    }
}

func (s *JobScheduler) scheduleTaxReminders() {
    job := Job{
        ID:          fmt.Sprintf("tax-reminders-%d", time.Now().Unix()),
        Type:        "send-tax-reminders",
        Queue:       "notifications",
        Data:        make(map[string]interface{}),
        MaxAttempts: 2,
        CreatedAt:   time.Now(),
    }
    
    if err := s.publishJob("jobs.notifications", job); err != nil {
        s.logger.Error("Failed to schedule tax reminders job", zap.Error(err))
    } else {
        s.logger.Info("Tax reminders job scheduled")
    }
}

func (s *JobScheduler) publishJob(subject string, job Job) error {
    data, err := json.Marshal(job)
    if err != nil {
        return fmt.Errorf("failed to marshal job: %w", err)
    }
    
    _, err = s.js.Publish(subject, data)
    if err != nil {
        return fmt.Errorf("failed to publish job to %s: %w", subject, err)
    }
    
    return nil
}

// Usage in main application
func setupScheduler(nc *nats.Conn, js nats.JetStreamContext, logger *zap.Logger) *JobScheduler {
    scheduler := NewJobScheduler(nc, js, logger)
    
    // Start scheduler in background
    go func() {
        if err := scheduler.Start(context.Background()); err != nil {
            logger.Fatal("Failed to start job scheduler", zap.Error(err))
        }
    }()
    
    return scheduler
}
```

## 10. Integration Architecture

### 10.1 External Integration Layer
```go
// internal/shared/domain/payment.go
package domain

import (
    "context"
    "time"
)

// PaymentGateway interface for external payment providers
type PaymentGateway interface {
    ProcessPayment(ctx context.Context, amount float64, method PaymentMethod) (*PaymentResult, error)
    RefundPayment(ctx context.Context, transactionID string) (*RefundResult, error)
    ValidateWebhook(signature, payload string) bool
}

type PaymentMethod struct {
    Provider string `json:"provider"` // "orange_money", "mtn_money", "wave"
    Currency string `json:"currency"` // "XOF", "USD"
    Details  map[string]string `json:"details"`
}

type PaymentResult struct {
    TransactionID string                   `json:"transaction_id"`
    Status        PaymentStatus            `json:"status"`
    Amount        float64                  `json:"amount"`
    Fees          float64                  `json:"fees"`
    Metadata      map[string]interface{}   `json:"metadata"`
}

// internal/modules/financial/infrastructure/mobile_money_adapter.go
package infrastructure

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type MobileMoneyAdapter struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string
    logger     *zap.Logger
}

func NewMobileMoneyAdapter(baseURL, apiKey string, logger *zap.Logger) *MobileMoneyAdapter {
    return &MobileMoneyAdapter{
        httpClient: &http.Client{Timeout: 30 * time.Second},
        baseURL:    baseURL,
        apiKey:     apiKey,
        logger:     logger,
    }
}

func (m *MobileMoneyAdapter) ProcessPayment(ctx context.Context, amount float64, method domain.PaymentMethod) (*domain.PaymentResult, error) {
    payload := map[string]interface{}{
        "amount":   amount,
        "currency": "XOF",
        "method":   method.Provider,
        "details":  method.Details,
    }
    
    jsonData, err := json.Marshal(payload)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal payment request: %w", err)
    }
    
    req, err := http.NewRequestWithContext(ctx, "POST", m.baseURL+"/payment", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+m.apiKey)
    
    resp, err := m.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("payment request failed: %w", err)
    }
    defer resp.Body.Close()
    
    var response struct {
        TransactionID string  `json:"transaction_id"`
        Status        string  `json:"status"`
        Fees          float64 `json:"fees"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    return &domain.PaymentResult{
        TransactionID: response.TransactionID,
        Status:        domain.PaymentStatus(response.Status),
        Amount:        amount,
        Fees:          response.Fees,
    }, nil
}

// Circuit Breaker for External Services using sony/gobreaker
type BankingService struct {
    breaker    *gobreaker.CircuitBreaker
    httpClient *http.Client
    logger     *zap.Logger
}

func NewBankingService(logger *zap.Logger) *BankingService {
    settings := gobreaker.Settings{
        Name:        "BankingAPI",
        MaxRequests: 3,
        Interval:    5 * time.Second,
        Timeout:     30 * time.Second,
        ReadyToTrip: func(counts gobreaker.Counts) bool {
            failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
            return counts.Requests >= 3 && failureRatio >= 0.6
        },
        OnStateChange: func(name string, from, to gobreaker.State) {
            logger.Info("Circuit breaker state changed",
                zap.String("name", name),
                zap.String("from", from.String()),
                zap.String("to", to.String()))
        },
    }
    
    return &BankingService{
        breaker:    gobreaker.NewCircuitBreaker(settings),
        httpClient: &http.Client{Timeout: 10 * time.Second},
        logger:     logger,
    }
}

func (b *BankingService) TransferFunds(ctx context.Context, transfer domain.Transfer) (*domain.TransferResult, error) {
    result, err := b.breaker.Execute(func() (interface{}, error) {
        return b.callBankAPI(ctx, transfer)
    })
    
    if err != nil {
        return nil, fmt.Errorf("bank transfer failed: %w", err)
    }
    
    return result.(*domain.TransferResult), nil
}
```

### 10.2 Webhook Handling
```go
// internal/modules/financial/interfaces/http/webhook_handler.go
package http

import (
    "encoding/json"
    "fmt"
    "net/http"
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "io"
    
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
    
    "maagi/internal/modules/financial/application"
)

type WebhookHandler struct {
    webhookService *application.WebhookService
    logger         *zap.Logger
    secrets        map[string]string // provider -> webhook secret
}

func NewWebhookHandler(webhookService *application.WebhookService, logger *zap.Logger) *WebhookHandler {
    return &WebhookHandler{
        webhookService: webhookService,
        logger:        logger,
        secrets: map[string]string{
            "orange_money": os.Getenv("ORANGE_MONEY_WEBHOOK_SECRET"),
            "mtn_money":   os.Getenv("MTN_MONEY_WEBHOOK_SECRET"),
            "wave":        os.Getenv("WAVE_WEBHOOK_SECRET"),
        },
    }
}

func (h *WebhookHandler) HandlePaymentWebhook(c *gin.Context) {
    provider := c.Param("provider")
    signature := c.GetHeader("X-Signature")
    
    // Read request body
    body, err := io.ReadAll(c.Request.Body)
    if err != nil {
        h.logger.Error("Failed to read webhook body", zap.Error(err))
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
        return
    }
    
    // Verify webhook signature
    if !h.verifySignature(provider, body, signature) {
        h.logger.Warn("Invalid webhook signature", 
            zap.String("provider", provider),
            zap.String("signature", signature))
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_signature"})
        return
    }
    
    // Parse webhook payload
    var payload map[string]interface{}
    if err := json.Unmarshal(body, &payload); err != nil {
        h.logger.Error("Failed to parse webhook payload", zap.Error(err))
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_payload"})
        return
    }
    
    // Process webhook asynchronously
    go func() {
        ctx := c.Request.Context()
        if err := h.webhookService.ProcessPaymentUpdate(ctx, provider, payload); err != nil {
            h.logger.Error("Failed to process webhook",
                zap.String("provider", provider),
                zap.Error(err))
        }
    }()
    
    c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *WebhookHandler) verifySignature(provider string, body []byte, signature string) bool {
    secret, exists := h.secrets[provider]
    if !exists {
        return false
    }
    
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(body)
    expectedSignature := hex.EncodeToString(mac.Sum(nil))
    
    return hmac.Equal([]byte(signature), []byte("sha256="+expectedSignature))
}

// Register webhook routes
func RegisterWebhookRoutes(router *gin.RouterGroup, handler *WebhookHandler) {
    webhooks := router.Group("/webhooks")
    {
        webhooks.POST("/payment/:provider", handler.HandlePaymentWebhook)
        webhooks.POST("/bank/:provider", handler.HandleBankWebhook)
        webhooks.POST("/tax/:provider", handler.HandleTaxWebhook)
    }
}
```

## 11. Caching Strategy

### 11.1 Multi-Level Caching
```go
// internal/shared/infrastructure/cache/cache_service.go
package cache

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    
    "github.com/go-redis/redis/v8"
    "github.com/patrickmn/go-cache"
    "go.uber.org/zap"
)

type CacheService struct {
    // L1 Cache - In-memory (go-cache)
    memoryCache *cache.Cache
    // L2 Cache - Redis
    redisClient *redis.Client
    logger      *zap.Logger
}

type CacheOptions struct {
    TTL            time.Duration
    SkipMemory     bool
    SkipRedis      bool
    RefreshOnHit   bool
}

func NewCacheService(redisClient *redis.Client, logger *zap.Logger) *CacheService {
    return &CacheService{
        memoryCache: cache.New(5*time.Minute, 10*time.Minute), // 5min default, 10min cleanup
        redisClient: redisClient,
        logger:      logger,
    }
}

// Get from L1 cache (memory)
func (c *CacheService) GetFromMemory(key string) (interface{}, bool) {
    return c.memoryCache.Get(key)
}

// Get from L2 cache (Redis)
func (c *CacheService) GetFromRedis(ctx context.Context, key string) ([]byte, error) {
    data, err := c.redisClient.Get(ctx, key).Bytes()
    if err != nil {
        if err == redis.Nil {
            return nil, nil // Cache miss
        }
        return nil, fmt.Errorf("redis get error: %w", err)
    }
    return data, nil
}

// Cache-aside pattern with multi-level support
func (c *CacheService) GetWithCache(
    ctx context.Context,
    key string,
    factory func() (interface{}, error),
    options CacheOptions,
) (interface{}, error) {
    // Set default TTL if not specified
    if options.TTL == 0 {
        options.TTL = time.Hour
    }
    
    // Check L1 Cache first
    if !options.SkipMemory {
        if data, found := c.GetFromMemory(key); found {
            c.logger.Debug("Cache hit - L1", zap.String("key", key))
            return data, nil
        }
    }
    
    // Check L2 Cache (Redis)
    if !options.SkipRedis {
        data, err := c.GetFromRedis(ctx, key)
        if err != nil {
            c.logger.Warn("Redis cache error", zap.String("key", key), zap.Error(err))
        } else if data != nil {
            c.logger.Debug("Cache hit - L2", zap.String("key", key))
            
            // Deserialize and store in L1
            var result interface{}
            if err := json.Unmarshal(data, &result); err == nil && !options.SkipMemory {
                c.memoryCache.Set(key, result, options.TTL)
            }
            return result, nil
        }
    }
    
    // Cache miss - fetch from source
    c.logger.Debug("Cache miss", zap.String("key", key))
    data, err := factory()
    if err != nil {
        return nil, err
    }
    
    // Store in cache layers
    c.SetCache(ctx, key, data, options)
    
    return data, nil
}

// Set data in both cache layers
func (c *CacheService) SetCache(ctx context.Context, key string, data interface{}, options CacheOptions) {
    // Store in L1 (memory)
    if !options.SkipMemory {
        c.memoryCache.Set(key, data, options.TTL)
    }
    
    // Store in L2 (Redis)
    if !options.SkipRedis {
        jsonData, err := json.Marshal(data)
        if err != nil {
            c.logger.Error("Failed to marshal cache data", zap.Error(err))
            return
        }
        
        if err := c.redisClient.Set(ctx, key, jsonData, options.TTL).Err(); err != nil {
            c.logger.Error("Failed to set Redis cache", zap.String("key", key), zap.Error(err))
        }
    }
}

// Invalidate cache key from both layers
func (c *CacheService) Invalidate(ctx context.Context, key string) {
    c.memoryCache.Delete(key)
    
    if err := c.redisClient.Del(ctx, key).Err(); err != nil {
        c.logger.Error("Failed to delete from Redis", zap.String("key", key), zap.Error(err))
    }
}

// Cache warming for frequently accessed data
func (c *CacheService) WarmCache(ctx context.Context, keys []string, factory func(string) (interface{}, error)) {
    for _, key := range keys {
        go func(k string) {
            if _, err := c.GetWithCache(ctx, k, func() (interface{}, error) {
                return factory(k)
            }, CacheOptions{TTL: time.Hour}); err != nil {
                c.logger.Error("Cache warm failed", zap.String("key", k), zap.Error(err))
            }
        }(key)
    }
}

// Usage example in service layer
type PropertyService struct {
    cacheService *CacheService
    repository   domain.PropertyRepository
}

func (s *PropertyService) GetProperty(ctx context.Context, id string) (*domain.Property, error) {
    cacheKey := fmt.Sprintf("property:%s", id)
    
    result, err := s.cacheService.GetWithCache(ctx, cacheKey, func() (interface{}, error) {
        return s.repository.FindByID(ctx, id)
    }, CacheOptions{
        TTL: 30 * time.Minute,
    })
    
    if err != nil {
        return nil, err
    }
    
    return result.(*domain.Property), nil
}
```

## 12. Monitoring & Observability (Go Implementation)

### 12.1 Prometheus Metrics Integration
```go
// internal/shared/infrastructure/metrics/prometheus.go
package metrics

import (
    "net/http"
    "strconv"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

type PrometheusMetrics struct {
    // HTTP Metrics
    httpRequestDuration *prometheus.HistogramVec
    httpRequestsTotal   *prometheus.CounterVec
    httpRequestSize     *prometheus.HistogramVec
    
    // Business Metrics
    propertiesListed    prometheus.Counter
    rentCollected       *prometheus.CounterVec
    activeLeases        prometheus.Gauge
    ownerRegistrations  prometheus.Counter
    
    // System Metrics
    dbConnections       prometheus.Gauge
    natsConnections     prometheus.Gauge
    backgroundJobs      *prometheus.CounterVec
}

func NewPrometheusMetrics() *PrometheusMetrics {
    return &PrometheusMetrics{
        // HTTP Metrics
        httpRequestDuration: promauto.NewHistogramVec(
            prometheus.HistogramOpts{
                Name: "http_request_duration_seconds",
                Help: "Duration of HTTP requests in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "route", "status_code"},
        ),
        httpRequestsTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "http_requests_total",
                Help: "Total number of HTTP requests",
            },
            []string{"method", "route", "status_code"},
        ),
        httpRequestSize: promauto.NewHistogramVec(
            prometheus.HistogramOpts{
                Name: "http_request_size_bytes",
                Help: "Size of HTTP requests in bytes",
            },
            []string{"method", "route"},
        ),
        
        // Business Metrics
        propertiesListed: promauto.NewCounter(prometheus.CounterOpts{
            Name: "properties_listed_total",
            Help: "Total number of properties listed",
        }),
        rentCollected: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "rent_collected_total",
                Help: "Total rent amount collected",
            },
            []string{"payment_method", "currency"},
        ),
        activeLeases: promauto.NewGauge(prometheus.GaugeOpts{
            Name: "active_leases_current",
            Help: "Current number of active leases",
        }),
        ownerRegistrations: promauto.NewCounter(prometheus.CounterOpts{
            Name: "owner_registrations_total",
            Help: "Total number of owner registrations",
        }),
        
        // System Metrics
        dbConnections: promauto.NewGauge(prometheus.GaugeOpts{
            Name: "database_connections_current",
            Help: "Current number of database connections",
        }),
        natsConnections: promauto.NewGauge(prometheus.GaugeOpts{
            Name: "nats_connections_current",
            Help: "Current number of NATS connections",
        }),
        backgroundJobs: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "background_jobs_total",
                Help: "Total number of background jobs processed",
            },
            []string{"job_type", "status"},
        ),
    }
}

// Gin middleware for HTTP metrics
func (m *PrometheusMetrics) GinMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        duration := time.Since(start).Seconds()
        statusCode := strconv.Itoa(c.Writer.Status())
        
        m.httpRequestDuration.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
            statusCode,
        ).Observe(duration)
        
        m.httpRequestsTotal.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
            statusCode,
        ).Inc()
        
        m.httpRequestSize.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
        ).Observe(float64(c.Request.ContentLength))
    }
}

// Business metrics methods
func (m *PrometheusMetrics) IncPropertyListed() {
    m.propertiesListed.Inc()
}

func (m *PrometheusMetrics) RecordRentCollection(amount float64, method, currency string) {
    m.rentCollected.WithLabelValues(method, currency).Add(amount)
}

func (m *PrometheusMetrics) SetActiveLeases(count float64) {
    m.activeLeases.Set(count)
}

func (m *PrometheusMetrics) IncOwnerRegistration() {
    m.ownerRegistrations.Inc()
}

func (m *PrometheusMetrics) RecordBackgroundJob(jobType, status string) {
    m.backgroundJobs.WithLabelValues(jobType, status).Inc()
}

// HTTP handler for Prometheus metrics endpoint
func (m *PrometheusMetrics) Handler() http.Handler {
    return promhttp.Handler()
}
```

### 12.2 Health Checks System
```go
// internal/shared/infrastructure/health/checks.go
package health

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/go-redis/redis/v8"
    "github.com/nats-io/nats.go"
    "gorm.io/gorm"
)

type HealthChecker struct {
    db          *gorm.DB
    redis       *redis.Client
    nats        *nats.Conn
    version     string
    environment string
}

type HealthStatus struct {
    Status      string                 `json:"status"`
    Version     string                 `json:"version"`
    Environment string                 `json:"environment"`
    Timestamp   time.Time             `json:"timestamp"`
    Checks      map[string]CheckResult `json:"checks"`
    Uptime      time.Duration         `json:"uptime"`
}

type CheckResult struct {
    Status    string        `json:"status"`
    Message   string        `json:"message,omitempty"`
    Duration  time.Duration `json:"duration"`
    Timestamp time.Time     `json:"timestamp"`
}

var startTime = time.Now()

func NewHealthChecker(db *gorm.DB, redis *redis.Client, nats *nats.Conn, version, env string) *HealthChecker {
    return &HealthChecker{
        db:          db,
        redis:       redis,
        nats:        nats,
        version:     version,
        environment: env,
    }
}

func (h *HealthChecker) Check(c *gin.Context) {
    ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()
    
    checks := make(map[string]CheckResult)
    
    // Run all health checks
    checks["database"] = h.checkDatabase(ctx)
    checks["redis"] = h.checkRedis(ctx)
    checks["nats"] = h.checkNATS(ctx)
    checks["disk_space"] = h.checkDiskSpace(ctx)
    checks["memory"] = h.checkMemory(ctx)
    
    // Determine overall status
    overallStatus := "healthy"
    for _, check := range checks {
        if check.Status != "healthy" {
            overallStatus = "unhealthy"
            break
        }
    }
    
    status := HealthStatus{
        Status:      overallStatus,
        Version:     h.version,
        Environment: h.environment,
        Timestamp:   time.Now(),
        Checks:      checks,
        Uptime:      time.Since(startTime),
    }
    
    httpStatus := http.StatusOK
    if overallStatus == "unhealthy" {
        httpStatus = http.StatusServiceUnavailable
    }
    
    c.JSON(httpStatus, status)
}

func (h *HealthChecker) checkDatabase(ctx context.Context) CheckResult {
    start := time.Now()
    
    sqlDB, err := h.db.DB()
    if err != nil {
        return CheckResult{
            Status:    "unhealthy",
            Message:   "Failed to get database connection: " + err.Error(),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    if err := sqlDB.PingContext(ctx); err != nil {
        return CheckResult{
            Status:    "unhealthy",
            Message:   "Database ping failed: " + err.Error(),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    // Check connection pool stats
    stats := sqlDB.Stats()
    if stats.OpenConnections > stats.MaxOpenConnections*80/100 {
        return CheckResult{
            Status:    "degraded",
            Message:   "Database connection pool usage is high",
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    return CheckResult{
        Status:    "healthy",
        Duration:  time.Since(start),
        Timestamp: time.Now(),
    }
}

func (h *HealthChecker) checkRedis(ctx context.Context) CheckResult {
    start := time.Now()
    
    _, err := h.redis.Ping(ctx).Result()
    if err != nil {
        return CheckResult{
            Status:    "unhealthy",
            Message:   "Redis ping failed: " + err.Error(),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    return CheckResult{
        Status:    "healthy",
        Duration:  time.Since(start),
        Timestamp: time.Now(),
    }
}

func (h *HealthChecker) checkNATS(ctx context.Context) CheckResult {
    start := time.Now()
    
    if !h.nats.IsConnected() {
        return CheckResult{
            Status:    "unhealthy",
            Message:   "NATS connection is down",
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    // Check if JetStream is available
    js, err := h.nats.JetStream()
    if err != nil {
        return CheckResult{
            Status:    "degraded",
            Message:   "JetStream not available: " + err.Error(),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    // Test JetStream with a simple operation
    _, err = js.AccountInfo()
    if err != nil {
        return CheckResult{
            Status:    "degraded",
            Message:   "JetStream account info failed: " + err.Error(),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    return CheckResult{
        Status:    "healthy",
        Duration:  time.Since(start),
        Timestamp: time.Now(),
    }
}

func (h *HealthChecker) checkDiskSpace(ctx context.Context) CheckResult {
    // Implementation depends on OS
    // This is a simplified version
    start := time.Now()
    
    return CheckResult{
        Status:    "healthy",
        Duration:  time.Since(start),
        Timestamp: time.Now(),
    }
}

func (h *HealthChecker) checkMemory(ctx context.Context) CheckResult {
    start := time.Now()
    
    // Check Go runtime memory stats
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    
    // Alert if heap size is over 1GB (adjust based on your requirements)
    if m.HeapInuse > 1024*1024*1024 {
        return CheckResult{
            Status:    "degraded",
            Message:   fmt.Sprintf("High memory usage: %d MB", m.HeapInuse/1024/1024),
            Duration:  time.Since(start),
            Timestamp: time.Now(),
        }
    }
    
    return CheckResult{
        Status:    "healthy",
        Duration:  time.Since(start),
        Timestamp: time.Now(),
    }
}

// Liveness probe - simple endpoint that returns OK if the service is running
func (h *HealthChecker) Liveness(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "alive",
        "timestamp": time.Now(),
    })
}

// Readiness probe - checks if the service is ready to handle requests
func (h *HealthChecker) Readiness(c *gin.Context) {
    ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
    defer cancel()
    
    // Check critical dependencies only
    checks := map[string]CheckResult{
        "database": h.checkDatabase(ctx),
    }
    
    ready := true
    for _, check := range checks {
        if check.Status == "unhealthy" {
            ready = false
            break
        }
    }
    
    status := "ready"
    httpStatus := http.StatusOK
    if !ready {
        status = "not_ready"
        httpStatus = http.StatusServiceUnavailable
    }
    
    c.JSON(httpStatus, gin.H{
        "status": status,
        "checks": checks,
        "timestamp": time.Now(),
    })
}
```

### 12.3 Application Logging with Zap
```go
// internal/shared/infrastructure/logger/zap.go
package logger

import (
    "context"
    "os"
    
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
    "github.com/gin-gonic/gin"
)

type Logger struct {
    zap *zap.Logger
}

func NewLogger(env string) (*Logger, error) {
    var config zap.Config
    
    if env == "production" {
        config = zap.NewProductionConfig()
        config.EncoderConfig.TimeKey = "timestamp"
        config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    } else {
        config = zap.NewDevelopmentConfig()
        config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
    }
    
    logger, err := config.Build(
        zap.AddCallerSkip(1),
        zap.AddStacktrace(zapcore.ErrorLevel),
    )
    if err != nil {
        return nil, err
    }
    
    return &Logger{zap: logger}, nil
}

func (l *Logger) Info(msg string, fields ...zap.Field) {
    l.zap.Info(msg, fields...)
}

func (l *Logger) Error(msg string, fields ...zap.Field) {
    l.zap.Error(msg, fields...)
}

func (l *Logger) Warn(msg string, fields ...zap.Field) {
    l.zap.Warn(msg, fields...)
}

func (l *Logger) Debug(msg string, fields ...zap.Field) {
    l.zap.Debug(msg, fields...)
}

// Gin middleware for request logging
func (l *Logger) GinMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        
        c.Next()
        
        duration := time.Since(start)
        
        l.zap.Info("HTTP Request",
            zap.String("method", c.Request.Method),
            zap.String("path", path),
            zap.Int("status", c.Writer.Status()),
            zap.Duration("duration", duration),
            zap.String("client_ip", c.ClientIP()),
            zap.String("user_agent", c.Request.UserAgent()),
            zap.Int("response_size", c.Writer.Size()),
        )
    }
}

// Context-aware logging
func (l *Logger) WithContext(ctx context.Context) *Logger {
    // Extract trace ID, user ID, etc. from context
    fields := []zap.Field{}
    
    if traceID := ctx.Value("trace_id"); traceID != nil {
        fields = append(fields, zap.String("trace_id", traceID.(string)))
    }
    
    if userID := ctx.Value("user_id"); userID != nil {
        fields = append(fields, zap.String("user_id", userID.(string)))
    }
    
    return &Logger{
        zap: l.zap.With(fields...),
    }
}

func (l *Logger) Sync() error {
    return l.zap.Sync()
}
```

### 12.4 OpenTelemetry Tracing
```go
// internal/shared/infrastructure/tracing/otel.go
package tracing

import (
    "context"
    "time"
    
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/sdk/resource"
    "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
    "github.com/gin-gonic/gin"
)

func InitTracing(serviceName, jaegerEndpoint string) error {
    // Create Jaeger exporter
    exporter, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(jaegerEndpoint)))
    if err != nil {
        return err
    }
    
    // Create resource
    res, err := resource.New(context.Background(),
        resource.WithAttributes(
            semconv.ServiceNameKey.String(serviceName),
            semconv.ServiceVersionKey.String("1.0.0"),
        ),
    )
    if err != nil {
        return err
    }
    
    // Create trace provider
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),
        trace.WithResource(res),
        trace.WithSampler(trace.AlwaysSample()),
    )
    
    otel.SetTracerProvider(tp)
    
    return nil
}

// Gin middleware for tracing
func TracingMiddleware(serviceName string) gin.HandlerFunc {
    tracer := otel.Tracer(serviceName)
    
    return func(c *gin.Context) {
        ctx, span := tracer.Start(c.Request.Context(), c.Request.Method+" "+c.FullPath())
        defer span.End()
        
        // Add attributes
        span.SetAttributes(
            attribute.String("http.method", c.Request.Method),
            attribute.String("http.url", c.Request.URL.String()),
            attribute.String("http.route", c.FullPath()),
            attribute.String("http.user_agent", c.Request.UserAgent()),
        )
        
        // Store context
        c.Request = c.Request.WithContext(ctx)
        
        c.Next()
        
        // Add response attributes
        span.SetAttributes(
            attribute.Int("http.status_code", c.Writer.Status()),
            attribute.Int("http.response_size", c.Writer.Size()),
        )
    }
}
```

## 13. Deployment Architecture

### 13.1 Docker Configuration
```dockerfile
# Multi-stage build
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production

FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/node_modules ./node_modules
COPY . .
RUN npm run build

EXPOSE 3000
CMD ["npm", "run", "start:prod"]
```

### 13.2 Production Deployment
```yaml
# docker-compose.yml for production
version: '3.8'
services:
  app:
    image: maggi-app:latest
    replicas: 3
    environment:
      NODE_ENV: production
      DATABASE_URL: ${DATABASE_URL}
      REDIS_URL: ${REDIS_URL}
    ports:
      - "3000-3002:3000"
    depends_on:
      - postgres
      - redis
    
  postgres:
    image: postgres:15
    volumes:
      - postgres_data:/var/lib/postgresql/data
    environment:
      POSTGRES_DB: maggi
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    
  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
    
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
      - ./certs:/etc/nginx/certs
    depends_on:
      - app
```

## 14. Development Workflow

### 14.1 Local Development Setup
```bash
# Development environment setup
npm install
cp .env.example .env
docker-compose -f docker-compose.dev.yml up -d
npm run migration:run
npm run seed:dev
npm run start:dev
```

### 14.2 Testing Strategy
```typescript
// Unit Test Example
describe('PropertyService', () => {
  let service: PropertyService;
  let repository: MockRepository<Property>;
  
  beforeEach(async () => {
    const module = await Test.createTestingModule({
      providers: [
        PropertyService,
        {
          provide: getRepositoryToken(Property),
          useClass: MockRepository
        }
      ]
    }).compile();
    
    service = module.get<PropertyService>(PropertyService);
    repository = module.get(getRepositoryToken(Property));
  });
  
  describe('createProperty', () => {
    it('should create a property', async () => {
      const dto = { address: '123 Main St', ownerId: 'owner-123' };
      const property = await service.createProperty(dto);
      
      expect(property).toBeDefined();
      expect(repository.save).toHaveBeenCalledWith(expect.objectContaining(dto));
    });
  });
});

// Integration Test
describe('Property API', () => {
  it('POST /properties should create property', async () => {
    const response = await request(app.getHttpServer())
      .post('/properties')
      .set('Authorization', `Bearer ${token}`)
      .send({
        address: '123 Main St',
        ownerId: 'owner-123'
      })
      .expect(201);
    
    expect(response.body.data).toHaveProperty('id');
  });
});
```

## 15. Performance Optimization

### 15.1 Database Optimization
- **Connection Pooling**: 20-50 connections based on load
- **Query Optimization**: Explain analyze for slow queries
- **Indexing Strategy**: B-tree for equality, GiST for JSONB
- **Partitioning**: Consider for large tables (>10M rows)

### 15.2 Application Optimization
- **Lazy Loading**: Module lazy loading in NestJS
- **Compression**: Gzip/Brotli for API responses
- **Rate Limiting**: Per-user and per-IP limits
- **Request Batching**: GraphQL DataLoader pattern

## 16. Migration Strategy

### 16.1 Phase 1: Foundation (Months 1-2)
- Core domain models
- Basic CRUD operations
- Authentication & authorization
- Property and owner management

### 16.2 Phase 2: Rental Operations (Month 3)
- Lease management
- Tenant portal
- Rent collection
- Basic reporting

### 16.3 Phase 3: Financial Features (Month 4)
- Payment processing
- Invoice generation
- Owner statements
- Commission calculation

### 16.4 Phase 4: Advanced Features (Months 5-6)
- Tax management
- Maintenance workflows
- Document management
- Mobile application

## 17. Scaling Strategy

### 17.1 Vertical Scaling (Initial)
- Increase server resources (CPU, RAM)
- Database performance tuning
- Query optimization
- Caching implementation

### 17.2 Horizontal Scaling (When Needed)
- Load balancer with multiple app instances
- Read replicas for database
- Redis cluster for caching
- CDN for static assets

### 17.3 Future Migration Path
If microservices become necessary:
1. Extract modules with clear boundaries
2. Start with stateless modules (notifications, reports)
3. Implement API gateway
4. Gradual migration of core modules
5. Maintain backward compatibility

## 18. Cost Estimation

### 18.1 Infrastructure Costs (Monthly) - Go + NATS Stack
- **Application Servers**: 2x 2vCPU, 4GB RAM (~$60) *Go's efficiency*
- **Database**: PostgreSQL managed instance (~$50)
- **NATS**: Self-hosted on app servers (~$0) *Lightweight*
- **Redis**: Managed Redis (~$25)
- **Storage**: 100GB for documents (~$10)
- **Bandwidth**: 1TB transfer (~$50)
- **Monitoring**: Prometheus + Grafana (~$25) *Self-hosted*
- **Total**: ~$220/month *25% savings vs Node.js*

### 18.2 Go + NATS Benefits
- **Lower Resource Usage**: Go's efficiency reduces server costs
- **Built-in Concurrency**: Better performance per vCPU
- **NATS Lightweight**: Minimal overhead compared to Redis/Bull
- **Single Binary**: Simplified deployment and container images
- **Better Memory Management**: No garbage collection pauses

### 18.3 Operational Benefits
- **Single Binary Deployment**: Simplified DevOps
- **Faster Cold Starts**: Go applications start quickly
- **Better Monitoring**: Built-in metrics with Prometheus
- **Container Efficiency**: Smaller Docker images
- **Cross-platform**: Single codebase runs everywhere

## 19. Conclusion

This modular monolith architecture provides a pragmatic, production-ready foundation for the MAGGI Real Estate Management System. It balances simplicity with scalability, offering:

- **Operational Simplicity**: Easy to deploy, monitor, and maintain
- **Development Velocity**: Faster development with fewer moving parts
- **Cost Effectiveness**: Lower infrastructure and operational costs
- **Future Flexibility**: Clear migration path to microservices if needed
- **Business Alignment**: Modules match business capabilities

The architecture is designed to handle current requirements efficiently while maintaining the flexibility to evolve as the business grows.