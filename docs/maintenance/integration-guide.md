# Maintenance Module Integration Guide

## Overview

The Maintenance Module is designed to seamlessly integrate with other MAAGI platform modules, providing a unified property management experience. This guide covers integration patterns, APIs, and best practices.

## Table of Contents

1. [Integration Architecture](#integration-architecture)
2. [Property Module Integration](#property-module-integration)
3. [Rental Module Integration](#rental-module-integration)
4. [Event-Driven Integration](#event-driven-integration)
5. [API Integration](#api-integration)
6. [Database Integration](#database-integration)
7. [Authentication & Authorization](#authentication--authorization)
8. [Testing Integration](#testing-integration)
9. [Troubleshooting](#troubleshooting)

---

## Integration Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         MAAGI Platform                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Property   │  │ Maintenance  │  │    Rental    │          │
│  │    Module    │←→│    Module    │←→│    Module    │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
│         ↑                  ↑                  ↑                  │
│         └──────────────────┴──────────────────┘                  │
│                            │                                     │
│                    ┌───────▼────────┐                           │
│                    │  Event Bus /   │                           │
│                    │  Message Queue │                           │
│                    └────────────────┘                           │
│                            │                                     │
│                    ┌───────▼────────┐                           │
│                    │   Database     │                           │
│                    │   (PostgreSQL) │                           │
│                    └────────────────┘                           │
└─────────────────────────────────────────────────────────────────┘
```

### Integration Patterns

1. **Direct API Integration**: Synchronous REST/gRPC calls between modules
2. **Event-Driven Integration**: Asynchronous communication via event bus
3. **Database Integration**: Shared database with proper schema isolation
4. **Service Mesh Integration**: For microservices deployment

---

## Property Module Integration

### Overview

The Maintenance Module integrates with the Property Module to:
- Access property information
- Update property maintenance scores
- Track maintenance history per property
- Generate property-specific reports

### Integration Points

#### 1. Property Service Adapter

The adapter pattern is used to decouple the maintenance module from property module implementation details.

```go
// PropertyServiceAdapter interface
type PropertyServiceAdapter interface {
    GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error)
    GetPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID) ([]*PropertyInfo, error)
    ValidatePropertyAccess(ctx context.Context, propertyID, userID, tenantID domain.ID) error
    GetPropertyMaintenance(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyMaintenanceInfo, error)
    UpdatePropertyMaintenanceScore(ctx context.Context, propertyID, tenantID domain.ID, score float64) error
}
```

#### 2. Implementation Options

##### REST API Integration

```go
type PropertyServiceRESTAdapter struct {
    baseURL    string
    httpClient *http.Client
}

func (a *PropertyServiceRESTAdapter) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error) {
    url := fmt.Sprintf("%s/api/v1/properties/%s", a.baseURL, propertyID)
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("X-Tenant-ID", tenantID.String())
    req.Header.Set("Authorization", "Bearer " + getToken())
    
    resp, err := a.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var property PropertyInfo
    if err := json.NewDecoder(resp.Body).Decode(&property); err != nil {
        return nil, err
    }
    
    return &property, nil
}
```

##### gRPC Integration

```go
type PropertyServiceGRPCAdapter struct {
    client propertyv1.PropertyServiceClient
}

func (a *PropertyServiceGRPCAdapter) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error) {
    req := &propertyv1.GetPropertyRequest{
        PropertyId: propertyID.String(),
        TenantId:   tenantID.String(),
    }
    
    resp, err := a.client.GetProperty(ctx, req)
    if err != nil {
        return nil, err
    }
    
    return convertToPropertyInfo(resp.Property), nil
}
```

##### In-Process Integration

```go
type PropertyServiceDirectAdapter struct {
    propertyService *property.PropertyService
}

func (a *PropertyServiceDirectAdapter) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error) {
    property, err := a.propertyService.GetProperty(ctx, propertyID, tenantID)
    if err != nil {
        return nil, err
    }
    
    return mapToPropertyInfo(property), nil
}
```

### Usage Example

```go
// In your service initialization
propertyAdapter := adapters.NewPropertyServiceAdapter("http://property-service:8080")
propertyIntegrationService := services.NewPropertyIntegrationService(
    maintenanceRequestRepo,
    workOrderRepo,
    propertyAdapter,
    eventPublisher,
)

// Using the integration service
insights, err := propertyIntegrationService.GetPropertyMaintenanceInsights(
    ctx,
    propertyID,
    tenantID,
)
```

### Data Flow

```
Maintenance Request Created
         ↓
Validate Property Access
         ↓
Get Property Information
         ↓
Create Work Order
         ↓
Update Property Maintenance Score
         ↓
Notify Property Owner
```

---

## Rental Module Integration

### Overview

The Maintenance Module integrates with the Rental Module to:
- Allow tenants to create maintenance requests
- Validate tenant access rights
- Check lease terms for maintenance responsibilities
- Send notifications to tenants

### Integration Points

#### 1. Rental Service Adapter

```go
type RentalServiceAdapter interface {
    GetLeaseByProperty(ctx context.Context, propertyID, tenantID domain.ID) (*LeaseInfo, error)
    GetLeasesByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*LeaseInfo, error)
    ValidateTenantAccess(ctx context.Context, propertyID, tenantUserID, tenantID domain.ID) error
    GetTenantMaintenanceHistory(ctx context.Context, tenantUserID, tenantID domain.ID) (*TenantMaintenanceHistory, error)
    SendMaintenanceNotification(ctx context.Context, notification *MaintenanceNotificationRequest, tenantID domain.ID) error
    GetLeaseMaintenanceTerms(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseMaintenanceTerms, error)
    UpdateLeaseMaintenanceRecord(ctx context.Context, leaseID, tenantID domain.ID, record *LeaseMaintenanceRecord) error
}
```

#### 2. Tenant Request Flow

```go
// Service method for tenant maintenance requests
func (s *RentalIntegrationService) CreateMaintenanceRequestFromTenant(
    ctx context.Context,
    request *CreateMaintenanceRequestFromTenantRequest,
    tenantUserID, tenantID domain.ID,
) (*MaintenanceRequest, error) {
    // 1. Validate tenant has active lease
    lease, err := s.rentalAdapter.GetLeaseByProperty(ctx, request.PropertyID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to validate lease: %w", err)
    }
    
    // 2. Check maintenance terms
    terms, err := s.rentalAdapter.GetLeaseMaintenanceTerms(ctx, lease.ID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to get maintenance terms: %w", err)
    }
    
    // 3. Validate request against lease terms
    if err := s.validateAgainstLeaseTerms(request, terms); err != nil {
        return nil, err
    }
    
    // 4. Create maintenance request
    maintenanceRequest, err := s.createRequest(ctx, request, lease, tenantID)
    if err != nil {
        return nil, err
    }
    
    // 5. Send notifications
    s.sendTenantNotification(ctx, maintenanceRequest, lease)
    
    return maintenanceRequest, nil
}
```

### Lease-Based Access Control

```go
func (s *RentalIntegrationService) ValidateMaintenanceAccess(
    ctx context.Context,
    propertyID, tenantID domain.ID,
    requestedTime time.Time,
    isEmergency bool,
) (*AccessValidationResult, error) {
    lease, err := s.rentalAdapter.GetLeaseByProperty(ctx, propertyID, tenantID)
    if err != nil {
        return nil, err
    }
    
    // Check if lease is active
    if lease.Status != LeaseStatusActive {
        return &AccessValidationResult{
            Allowed: false,
            Reason:  "Lease is not active",
        }, nil
    }
    
    // Check maintenance hours (unless emergency)
    if !isEmergency {
        hour := requestedTime.Hour()
        if hour < lease.AllowedMaintenanceHours.StartHour || 
           hour > lease.AllowedMaintenanceHours.EndHour {
            return &AccessValidationResult{
                Allowed: false,
                Reason:  "Outside allowed maintenance hours",
            }, nil
        }
    }
    
    return &AccessValidationResult{
        Allowed: true,
    }, nil
}
```

---

## Event-Driven Integration

### Event Types

```go
// Domain events published by Maintenance Module
type MaintenanceRequestCreatedEvent struct {
    RequestID   domain.ID
    PropertyID  domain.ID
    TenantID    domain.ID
    Priority    MaintenancePriority
    CreatedAt   time.Time
}

type WorkOrderCompletedEvent struct {
    WorkOrderID  domain.ID
    RequestID    domain.ID
    PropertyID   domain.ID
    ContractorID domain.ID
    CompletedAt  time.Time
    Cost         Money
}

type ContractorPerformanceAlertEvent struct {
    ContractorID domain.ID
    AlertType    string
    Metric       string
    Value        float64
    Threshold    float64
}
```

### Event Publisher Implementation

```go
type EventPublisher interface {
    Publish(ctx context.Context, event interface{}) error
}

// RabbitMQ implementation
type RabbitMQEventPublisher struct {
    connection *amqp.Connection
    channel    *amqp.Channel
    exchange   string
}

func (p *RabbitMQEventPublisher) Publish(ctx context.Context, event interface{}) error {
    eventType := reflect.TypeOf(event).Name()
    
    body, err := json.Marshal(event)
    if err != nil {
        return err
    }
    
    return p.channel.PublishWithContext(
        ctx,
        p.exchange,
        eventType, // routing key
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        body,
            Headers: amqp.Table{
                "event_type": eventType,
                "timestamp":  time.Now().Unix(),
            },
        },
    )
}
```

### Event Consumers

```go
// Property Module event consumer
func HandleMaintenanceEvents(event interface{}) error {
    switch e := event.(type) {
    case MaintenanceRequestCreatedEvent:
        // Update property maintenance activity
        return updatePropertyActivity(e.PropertyID, e.CreatedAt)
        
    case WorkOrderCompletedEvent:
        // Update property maintenance score
        return recalculateMaintenanceScore(e.PropertyID)
        
    default:
        return nil
    }
}

// Rental Module event consumer
func HandleMaintenanceTenantEvents(event interface{}) error {
    switch e := event.(type) {
    case MaintenanceRequestCreatedEvent:
        // Notify tenant of request creation
        return notifyTenant(e.RequestID, "created")
        
    case WorkOrderCompletedEvent:
        // Notify tenant of completion
        return notifyTenant(e.RequestID, "completed")
        
    default:
        return nil
    }
}
```

---

## API Integration

### REST API Integration

#### Configuration

```yaml
# config/maintenance.yaml
integrations:
  property_service:
    base_url: ${PROPERTY_SERVICE_URL:http://property-service:8080}
    timeout: 30s
    retry_attempts: 3
    retry_delay: 1s
    
  rental_service:
    base_url: ${RENTAL_SERVICE_URL:http://rental-service:8080}
    timeout: 30s
    retry_attempts: 3
    retry_delay: 1s
```

#### HTTP Client with Retry Logic

```go
type HTTPClient struct {
    baseURL    string
    httpClient *http.Client
    retrier    *retry.Retrier
}

func (c *HTTPClient) DoWithRetry(req *http.Request) (*http.Response, error) {
    var resp *http.Response
    var err error
    
    err = c.retrier.Run(func() error {
        resp, err = c.httpClient.Do(req)
        if err != nil {
            return err
        }
        
        // Retry on 5xx errors
        if resp.StatusCode >= 500 {
            return fmt.Errorf("server error: %d", resp.StatusCode)
        }
        
        return nil
    })
    
    return resp, err
}
```

### gRPC Integration

#### Proto Definition

```protobuf
// maintenance.proto
syntax = "proto3";

package maintenance.v1;

service MaintenanceService {
    rpc CreateMaintenanceRequest(CreateMaintenanceRequestRequest) returns (MaintenanceRequest);
    rpc GetMaintenanceRequest(GetMaintenanceRequestRequest) returns (MaintenanceRequest);
    rpc ListMaintenanceRequests(ListMaintenanceRequestsRequest) returns (ListMaintenanceRequestsResponse);
}

message MaintenanceRequest {
    string id = 1;
    string title = 2;
    string description = 3;
    string category = 4;
    string priority = 5;
    string status = 6;
    string property_id = 7;
    google.protobuf.Timestamp created_at = 8;
}
```

#### Client Implementation

```go
type MaintenanceGRPCClient struct {
    conn   *grpc.ClientConn
    client maintenancev1.MaintenanceServiceClient
}

func NewMaintenanceGRPCClient(address string) (*MaintenanceGRPCClient, error) {
    conn, err := grpc.Dial(
        address,
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor()),
    )
    if err != nil {
        return nil, err
    }
    
    return &MaintenanceGRPCClient{
        conn:   conn,
        client: maintenancev1.NewMaintenanceServiceClient(conn),
    }, nil
}
```

---

## Database Integration

### Schema Isolation

Each module has its own schema in the shared database:

```sql
-- Maintenance module schema
CREATE SCHEMA IF NOT EXISTS maintenance;

-- Property module schema  
CREATE SCHEMA IF NOT EXISTS property;

-- Rental module schema
CREATE SCHEMA IF NOT EXISTS rental;

-- Set search path for maintenance module
SET search_path TO maintenance, public;
```

### Cross-Module Queries

For read-only cross-module queries, use database views:

```sql
-- View combining maintenance and property data
CREATE VIEW maintenance.property_maintenance_summary AS
SELECT 
    p.id AS property_id,
    p.title AS property_title,
    p.address,
    COUNT(mr.id) AS total_requests,
    COUNT(CASE WHEN mr.status = 'pending' THEN 1 END) AS pending_requests,
    AVG(mr.satisfaction_rating) AS avg_satisfaction
FROM property.properties p
LEFT JOIN maintenance.maintenance_requests mr ON mr.property_id = p.id
GROUP BY p.id, p.title, p.address;

-- Grant read access to maintenance module
GRANT SELECT ON maintenance.property_maintenance_summary TO maintenance_service;
```

### Foreign Key Relationships

Use soft foreign keys with application-level validation:

```go
// Validate property exists before creating maintenance request
func (s *MaintenanceRequestService) validatePropertyExists(ctx context.Context, propertyID domain.ID) error {
    property, err := s.propertyAdapter.GetProperty(ctx, propertyID, getTenantID(ctx))
    if err != nil {
        return fmt.Errorf("property validation failed: %w", err)
    }
    
    if property == nil {
        return ErrPropertyNotFound
    }
    
    return nil
}
```

---

## Authentication & Authorization

### Shared Authentication

All modules use the same JWT authentication:

```go
// Shared JWT middleware
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := extractToken(c)
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
            return
        }
        
        claims, err := validateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token"})
            return
        }
        
        c.Set("user_id", claims.UserID)
        c.Set("tenant_id", claims.TenantID)
        c.Set("roles", claims.Roles)
        c.Next()
    }
}
```

### Cross-Module Authorization

```go
// Service-to-service authentication
func (a *PropertyServiceAdapter) authenticateRequest(req *http.Request) {
    // Use service account token
    token := a.getServiceToken()
    req.Header.Set("Authorization", "Bearer " + token)
    
    // Add service identifier
    req.Header.Set("X-Service-Name", "maintenance-module")
    req.Header.Set("X-Service-Version", "v1")
}
```

### Role-Based Access

```go
type Permission string

const (
    PermissionCreateMaintenanceRequest Permission = "maintenance.request.create"
    PermissionApproveMaintenanceRequest Permission = "maintenance.request.approve"
    PermissionAssignWorkOrder Permission = "maintenance.workorder.assign"
    PermissionViewReports Permission = "maintenance.reports.view"
)

func CheckPermission(c *gin.Context, permission Permission) bool {
    roles := c.GetStringSlice("roles")
    
    for _, role := range roles {
        if hasPermission(role, permission) {
            return true
        }
    }
    
    return false
}
```

---

## Testing Integration

### Integration Test Setup

```go
// test/integration/setup.go
type IntegrationTestSuite struct {
    suite.Suite
    
    // Module services
    maintenanceService *maintenance.MaintenanceService
    propertyService    *property.PropertyService
    rentalService      *rental.RentalService
    
    // Test database
    db *gorm.DB
    
    // Test containers
    postgresContainer testcontainers.Container
    redisContainer    testcontainers.Container
}

func (s *IntegrationTestSuite) SetupSuite() {
    // Start test containers
    s.postgresContainer = startPostgresContainer()
    s.redisContainer = startRedisContainer()
    
    // Initialize database
    s.db = connectToTestDB()
    runMigrations(s.db)
    
    // Initialize services
    s.maintenanceService = initMaintenanceService(s.db)
    s.propertyService = initPropertyService(s.db)
    s.rentalService = initRentalService(s.db)
}
```

### Cross-Module Integration Tests

```go
func (s *IntegrationTestSuite) TestCreateMaintenanceRequestFromTenant() {
    // 1. Create test property
    property := s.createTestProperty()
    
    // 2. Create test lease
    lease := s.createTestLease(property.ID, testTenantID)
    
    // 3. Create maintenance request as tenant
    request := &CreateMaintenanceRequestFromTenantRequest{
        LeaseID:     lease.ID,
        Title:       "Test maintenance request",
        Description: "Test description",
        Category:    "plumbing",
        Priority:    "medium",
    }
    
    maintenanceRequest, err := s.maintenanceService.CreateRequestFromTenant(
        context.Background(),
        request,
        testTenantID,
    )
    
    // 4. Verify request created
    s.NoError(err)
    s.NotNil(maintenanceRequest)
    s.Equal(property.ID, maintenanceRequest.PropertyID)
    
    // 5. Verify property updated
    updatedProperty, err := s.propertyService.GetProperty(
        context.Background(),
        property.ID,
    )
    s.NoError(err)
    s.Equal(1, updatedProperty.PendingMaintenanceCount)
    
    // 6. Verify tenant notified
    notifications, err := s.rentalService.GetTenantNotifications(
        context.Background(),
        testTenantID,
    )
    s.NoError(err)
    s.Len(notifications, 1)
}
```

### Mock Adapters for Unit Tests

```go
type MockPropertyServiceAdapter struct {
    mock.Mock
}

func (m *MockPropertyServiceAdapter) GetProperty(
    ctx context.Context,
    propertyID, tenantID domain.ID,
) (*PropertyInfo, error) {
    args := m.Called(ctx, propertyID, tenantID)
    
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    
    return args.Get(0).(*PropertyInfo), args.Error(1)
}

// In your test
func TestPropertyIntegration(t *testing.T) {
    mockAdapter := new(MockPropertyServiceAdapter)
    
    mockAdapter.On("GetProperty", 
        mock.Anything,
        testPropertyID,
        testTenantID,
    ).Return(&PropertyInfo{
        ID:    testPropertyID,
        Title: "Test Property",
    }, nil)
    
    service := NewPropertyIntegrationService(
        mockRepo,
        mockAdapter,
        mockEventPublisher,
    )
    
    // Test your service
    insights, err := service.GetPropertyMaintenanceInsights(
        context.Background(),
        testPropertyID,
        testTenantID,
    )
    
    assert.NoError(t, err)
    assert.NotNil(t, insights)
    mockAdapter.AssertExpectations(t)
}
```

---

## Troubleshooting

### Common Integration Issues

#### 1. Service Discovery Issues

**Problem**: Cannot connect to other modules

**Solution**:
```yaml
# Use service discovery
services:
  property:
    url: ${PROPERTY_SERVICE_URL:http://property-service.default.svc.cluster.local:8080}
```

#### 2. Authentication Failures

**Problem**: 401 errors when calling other modules

**Solution**:
```go
// Ensure service token is refreshed
func (a *ServiceAdapter) ensureAuthenticated() error {
    if a.tokenExpired() {
        if err := a.refreshToken(); err != nil {
            return fmt.Errorf("token refresh failed: %w", err)
        }
    }
    return nil
}
```

#### 3. Data Consistency Issues

**Problem**: Stale data between modules

**Solution**:
```go
// Use eventual consistency patterns
func (s *IntegrationService) handlePropertyUpdate(propertyID domain.ID) {
    // Invalidate cache
    s.cache.Delete(fmt.Sprintf("property:%s", propertyID))
    
    // Queue background sync
    s.syncQueue.Add(SyncTask{
        Type:       "property",
        ResourceID: propertyID,
        Timestamp:  time.Now(),
    })
}
```

#### 4. Network Timeouts

**Problem**: Timeouts when calling other services

**Solution**:
```go
// Configure appropriate timeouts
client := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// Use context with timeout
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
```

### Debugging Integration

#### Enable Debug Logging

```go
// Add correlation IDs
func (a *ServiceAdapter) addCorrelationID(req *http.Request) {
    correlationID := uuid.New().String()
    req.Header.Set("X-Correlation-ID", correlationID)
    
    log.WithFields(log.Fields{
        "correlation_id": correlationID,
        "service":        "property",
        "method":         req.Method,
        "url":           req.URL.String(),
    }).Debug("Outgoing request")
}
```

#### Health Checks

```go
// Integration health endpoint
func (h *IntegrationHandler) GetIntegrationStatus(c *gin.Context) {
    status := map[string]interface{}{
        "property_integration": h.checkPropertyService(),
        "rental_integration":   h.checkRentalService(),
        "event_bus":           h.checkEventBus(),
        "database":            h.checkDatabase(),
    }
    
    c.JSON(200, status)
}

func (h *IntegrationHandler) checkPropertyService() map[string]interface{} {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    start := time.Now()
    _, err := h.propertyAdapter.GetProperty(ctx, testPropertyID, testTenantID)
    latency := time.Since(start)
    
    return map[string]interface{}{
        "status":  err == nil,
        "latency": latency.Milliseconds(),
        "error":   err,
    }
}
```

### Monitoring Integration

#### Metrics

```go
var (
    integrationRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "maintenance_integration_requests_total",
            Help: "Total number of integration requests",
        },
        []string{"service", "method", "status"},
    )
    
    integrationDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "maintenance_integration_duration_seconds",
            Help: "Duration of integration requests",
        },
        []string{"service", "method"},
    )
)

// Track metrics
func trackIntegrationMetrics(service, method string, start time.Time, err error) {
    status := "success"
    if err != nil {
        status = "error"
    }
    
    integrationRequests.WithLabelValues(service, method, status).Inc()
    integrationDuration.WithLabelValues(service, method).Observe(time.Since(start).Seconds())
}
```

#### Distributed Tracing

```go
// Add tracing to integration calls
func (a *PropertyServiceAdapter) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error) {
    span, ctx := opentracing.StartSpanFromContext(ctx, "property.GetProperty")
    defer span.Finish()
    
    span.SetTag("property_id", propertyID.String())
    span.SetTag("tenant_id", tenantID.String())
    
    // Make the actual call
    property, err := a.doGetProperty(ctx, propertyID, tenantID)
    
    if err != nil {
        span.SetTag("error", true)
        span.LogFields(
            log.String("error.message", err.Error()),
        )
    }
    
    return property, err
}
```

---

## Best Practices

1. **Use Circuit Breakers**: Prevent cascading failures
2. **Implement Retries**: Handle transient failures gracefully
3. **Cache Responses**: Reduce inter-service calls
4. **Version APIs**: Support backward compatibility
5. **Document Contracts**: Keep API documentation up-to-date
6. **Monitor Everything**: Track integration health and performance
7. **Test Integration**: Include integration tests in CI/CD
8. **Handle Failures Gracefully**: Provide fallback mechanisms
9. **Use Correlation IDs**: Track requests across services
10. **Implement Rate Limiting**: Protect services from overload