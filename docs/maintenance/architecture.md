# Maintenance Module Architecture

## Overview

The Maintenance Module follows a clean architecture pattern with Domain-Driven Design (DDD) principles, ensuring maintainability, testability, and scalability.

## Architectural Principles

### 1. Domain-Driven Design (DDD)
- **Entities**: Core business objects (MaintenanceRequest, WorkOrder, Contractor)
- **Value Objects**: Immutable objects (Money, Address, ContactInfo)
- **Aggregates**: Consistency boundaries for related entities
- **Domain Events**: Communication mechanism for state changes
- **Repositories**: Abstractions for data persistence

### 2. Clean Architecture
```
┌─────────────────────────────────────────────────────────────┐
│                      Presentation Layer                      │
│                    (Handlers, Routes, DTOs)                  │
├─────────────────────────────────────────────────────────────┤
│                     Application Layer                        │
│                  (Services, Use Cases, Events)               │
├─────────────────────────────────────────────────────────────┤
│                       Domain Layer                           │
│              (Entities, Value Objects, Rules)                │
├─────────────────────────────────────────────────────────────┤
│                    Infrastructure Layer                      │
│           (Repositories, Adapters, External APIs)            │
└─────────────────────────────────────────────────────────────┘
```

### 3. Dependency Rule
Dependencies only point inward. The domain layer has no dependencies on outer layers.

## Layer Descriptions

### Domain Layer

The heart of the application containing business logic and rules.

```go
// Example: MaintenanceRequest Entity
type MaintenanceRequest struct {
    ID          domain.ID
    Title       string
    Description string
    Category    MaintenanceCategory
    Priority    MaintenancePriority
    Status      MaintenanceRequestStatus
    PropertyID  domain.ID
    TenantID    domain.ID
    // ... other fields
}

// Business rule example
func (m *MaintenanceRequest) Approve(approverID domain.ID) error {
    if m.Status != MaintenanceRequestStatusPending {
        return ErrInvalidStatus
    }
    m.Status = MaintenanceRequestStatusApproved
    m.ApprovedBy = &approverID
    m.ApprovedAt = timePtr(time.Now())
    return nil
}
```

### Application Layer

Orchestrates domain objects to perform use cases.

```go
// Example: MaintenanceRequestService
type MaintenanceRequestService struct {
    repo           MaintenanceRequestRepository
    workOrderRepo  WorkOrderRepository
    eventPublisher EventPublisher
}

func (s *MaintenanceRequestService) ApproveRequest(
    ctx context.Context,
    requestID, approverID, tenantID domain.ID,
) (*MaintenanceRequest, error) {
    // 1. Retrieve request
    request, err := s.repo.GetByIDWithTenant(ctx, requestID, tenantID)
    if err != nil {
        return nil, err
    }
    
    // 2. Apply business rule
    if err := request.Approve(approverID); err != nil {
        return nil, err
    }
    
    // 3. Persist changes
    if err := s.repo.Update(ctx, request); err != nil {
        return nil, err
    }
    
    // 4. Publish event
    s.eventPublisher.Publish(MaintenanceRequestApprovedEvent{
        RequestID: requestID,
        ApprovedBy: approverID,
    })
    
    return request, nil
}
```

### Infrastructure Layer

Handles external concerns like databases and third-party services.

```go
// Example: Repository Implementation
type maintenanceRequestRepository struct {
    db *gorm.DB
}

func (r *maintenanceRequestRepository) GetByIDWithTenant(
    ctx context.Context,
    id, tenantID domain.ID,
) (*MaintenanceRequest, error) {
    var request MaintenanceRequest
    err := r.db.WithContext(ctx).
        Where("id = ? AND tenant_id = ?", id, tenantID).
        First(&request).Error
    if err != nil {
        return nil, err
    }
    return &request, nil
}
```

### Presentation Layer

Handles HTTP requests and responses.

```go
// Example: HTTP Handler
func (h *MaintenanceRequestHandler) ApproveMaintenanceRequest(c *gin.Context) {
    requestID, err := domain.ParseID(c.Param("id"))
    if err != nil {
        presentation.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", err)
        return
    }
    
    approverID := getUserID(c)
    tenantID := getTenantID(c)
    
    request, err := h.service.ApproveRequest(
        c.Request.Context(),
        requestID,
        approverID,
        tenantID,
    )
    if err != nil {
        presentation.HandleServiceError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, request)
}
```

## Design Patterns

### 1. Repository Pattern
Abstracts data access logic and provides a more object-oriented view of the persistence layer.

### 2. Service Pattern
Encapsulates business logic and coordinates between multiple repositories.

### 3. Adapter Pattern
Used for integrating with external services (Property and Rental modules).

### 4. Factory Pattern
Used for creating complex domain objects.

### 5. Strategy Pattern
Used for contractor selection algorithms and scheduling strategies.

### 6. Observer Pattern
Implemented through domain events for loose coupling.

## Data Flow

### Request Processing Flow
```
Client Request
    ↓
HTTP Handler (Presentation)
    ↓
Service Method (Application)
    ↓
Domain Logic (Domain)
    ↓
Repository (Infrastructure)
    ↓
Database
```

### Event Flow
```
Domain Event Created
    ↓
Event Publisher (Application)
    ↓
Event Bus (Infrastructure)
    ↓
Event Handlers (Various Modules)
```

## Integration Architecture

### Module Communication
```
┌──────────────────┐     ┌──────────────────┐     ┌──────────────────┐
│                  │     │                  │     │                  │
│  Property Module │←────│ Maintenance      │────→│  Rental Module   │
│                  │     │    Module        │     │                  │
└──────────────────┘     └──────────────────┘     └──────────────────┘
         ↑                        │                         ↑
         │                        │                         │
         └────────────────────────┴─────────────────────────┘
                          Event Bus / API Gateway
```

### Integration Points

1. **Property Module Integration**
   - Get property information
   - Validate property access
   - Update property maintenance scores
   - Retrieve property maintenance history

2. **Rental Module Integration**
   - Validate tenant access
   - Get lease information
   - Send tenant notifications
   - Update lease maintenance records

## Scalability Considerations

### Horizontal Scaling
- Stateless services enable easy horizontal scaling
- Database connection pooling for efficient resource usage
- Redis-based session management

### Vertical Scaling
- Optimized queries with proper indexing
- Batch processing for bulk operations
- Async processing for long-running tasks

### Caching Strategy
```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
┌──────▼──────┐
│   CDN Cache │ ← Static assets
└──────┬──────┘
       │
┌──────▼──────┐
│ API Gateway │
└──────┬──────┘
       │
┌──────▼──────┐
│ Redis Cache │ ← Frequently accessed data
└──────┬──────┘
       │
┌──────▼──────┐
│  Application│
└──────┬──────┘
       │
┌──────▼──────┐
│   Database  │
└─────────────┘
```

## Security Architecture

### Authentication & Authorization
```
JWT Token → Middleware → Role Check → Resource Access
```

### Data Security
- Tenant isolation at database level
- Encrypted sensitive data
- Secure communication over HTTPS
- Input sanitization and validation

## Deployment Architecture

### Containerized Deployment
```yaml
services:
  maintenance-api:
    image: maagi/maintenance:latest
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - REDIS_HOST=redis
    depends_on:
      - postgres
      - redis
  
  postgres:
    image: postgres:15
    volumes:
      - postgres_data:/var/lib/postgresql/data
  
  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
```

### Kubernetes Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: maintenance-module
spec:
  replicas: 3
  selector:
    matchLabels:
      app: maintenance
  template:
    metadata:
      labels:
        app: maintenance
    spec:
      containers:
      - name: maintenance
        image: maagi/maintenance:latest
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: host
```

## Monitoring Architecture

### Metrics Collection
```
Application Metrics → Prometheus → Grafana Dashboard
```

### Logging Pipeline
```
Application Logs → Fluentd → Elasticsearch → Kibana
```

### Distributed Tracing
```
OpenTelemetry → Jaeger → Trace Analysis
```

## Best Practices

1. **Single Responsibility**: Each component has one reason to change
2. **Dependency Injection**: Dependencies are injected, not created
3. **Interface Segregation**: Small, focused interfaces
4. **Error Handling**: Consistent error handling across layers
5. **Testing**: Unit tests for domain logic, integration tests for services
6. **Documentation**: Self-documenting code with clear naming
7. **Configuration**: Environment-based configuration
8. **Logging**: Structured logging with correlation IDs
9. **Monitoring**: Comprehensive metrics and health checks
10. **Security**: Defense in depth approach