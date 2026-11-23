# Enhanced Tenant/Role Architecture with Event-Driven & gRPC Improvements

**Date**: 2025-09-29
**Version**: 2.0
**Status**: Practical Architecture Enhancement
**Focus**: Leveraging Existing Event-Driven Architecture & gRPC for Core Issues

## Executive Summary

This enhanced proposal addresses the **core tenant hierarchy and role provisioning issues** while leveraging MAAGI's existing **event-driven architecture** and **gRPC** infrastructure. The focus is on **practical improvements** that solve immediate problems without over-engineering.

### Key Problem Areas Addressed

🎯 **ISSUE 1**: System admins incorrectly scoped to agency tenants
🎯 **ISSUE 2**: Missing role provisioning causing user creation failures
🎯 **ISSUE 3**: No cross-tenant access for system administrators
🎯 **ISSUE 4**: Self-registration flow needs event-driven reliability
🎯 **ISSUE 5**: Inter-module communication lacks type safety and performance

## Core Issues Analysis

### 🚨 Critical Problem: System Admin Tenant Hierarchy

**Current Broken State**:
- System admins are created in agency tenants
- No cross-tenant access mechanism
- System admins can't manage multiple tenants effectively
- Violates principle of separation of concerns

**Required Fix**:
- Create dedicated System Tenant (`tenant_type: 'system'`)
- Move system admins to System Tenant
- Implement cross-tenant access control
- Enable tenant context switching

### 🚨 Critical Problem: Missing Role Provisioning

**Current Broken State**:
- New tenants created with zero roles
- User provisioning fails: "no suitable admin role found"
- Manual role copying required
- Integration tests fail

**Required Fix**:
- Automatic role provisioning during tenant creation
- Template-based role sets
- Event-driven provisioning workflow
- Proper error handling and retry logic

### 🎯 Enhancement Opportunities

1. **Event-Driven Reliability**: Use existing NATS for async provisioning
2. **gRPC Type Safety**: Replace direct calls with gRPC contracts
3. **Better Error Handling**: Comprehensive failure recovery
4. **Self-Registration Flow**: Event choreography for registration saga

## Enhanced Architecture: Practical Event-Driven & gRPC

### Fixed Tenant Hierarchy

```mermaid
graph TB
    subgraph "System Tier"
        ST[System Tenant<br/>ID: 00000000-0000-0000-0000-000000000001]
        SA[System Admins]
        SRoles[System Roles<br/>platform_admin, support_admin]
    end

    subgraph "Agency Tier"
        AT1[Agency Tenant 1]
        AA1[Agency Admins]
        ARoles1[Agency Roles<br/>agency_admin, agent, owner]

        AT2[Agency Tenant 2]
        AA2[Agency Admins]
        ARoles2[Agency Roles<br/>agency_admin, agent, owner]
    end

    subgraph "Cross-Tenant Access"
        CTA[Cross-Tenant Access Control]
        JWT[Enhanced JWT with Tenant Context]
    end

    SA --> CTA
    CTA --> AT1
    CTA --> AT2

    ST --> SRoles
    AT1 --> ARoles1
    AT2 --> ARoles2
```

### Event-Driven Role Provisioning

```go
// Enhanced event-driven flow with gRPC
func (h *TenantCreatedEventHandler) Handle(ctx context.Context, event *domain.TenantCreatedEvent) error {
    // Use gRPC for reliable inter-module communication
    roleClient := h.grpcClients.RoleProvisioningService

    // Provision roles via gRPC with retry logic
    _, err := roleClient.ProvisionTenantRoles(ctx, &rolepb.ProvisionTenantRolesRequest{
        TenantId: event.GetAggregateID().String(),
        Template: event.Template,
        PlanType: event.PlanType,
        RequestId: uuid.New().String(),
    })

    if err != nil {
        // Publish retry event for failed provisioning
        retryEvent := domain.NewRoleProvisioningFailedEvent(
            event.GetAggregateID(),
            event.Template,
            event.PlanType,
            err.Error(),
        )
        return h.eventBus.Publish(ctx, retryEvent)
    }

    return nil
}
```

## Enhanced Domain Models

### Fixed Tenant Model with Type Classification

```go
package domain

// Enhanced Tenant with proper hierarchy
type Tenant struct {
    ID                  TenantID
    Name               string
    Slug               string
    TenantType         TenantType // NEW: "system" or "agency"
    Template           TemplateType
    PlanType           PlanType
    Status             TenantStatus
    IsSystemTenant     bool // NEW: true for system tenant
    CrossTenantEnabled bool // NEW: cross-tenant access capability
    Settings           TenantSettings
    CreatedAt          time.Time
    UpdatedAt          time.Time
}

type TenantType string

const (
    TenantTypeSystem TenantType = "system"
    TenantTypeAgency TenantType = "agency"
)

// Enhanced TenantCreated event
type TenantCreatedEvent struct {
    BaseDomainEvent
    TenantID      TenantID     `json:"tenant_id"`
    Name          string       `json:"name"`
    TenantType    TenantType   `json:"tenant_type"` // NEW
    Template      TemplateType `json:"template"`
    PlanType      PlanType     `json:"plan_type"`
    AdminEmail    string       `json:"admin_email"`
    RequestSource string       `json:"request_source"`
}

// Role provisioning events
type RoleProvisioningRequestedEvent struct {
    BaseDomainEvent
    TenantID    TenantID     `json:"tenant_id"`
    Template    TemplateType `json:"template"`
    PlanType    PlanType     `json:"plan_type"`
    RequestedBy string       `json:"requested_by"`
}

type RoleProvisioningCompletedEvent struct {
    BaseDomainEvent
    TenantID     TenantID `json:"tenant_id"`
    RolesCreated []string `json:"roles_created"`
    Duration     string   `json:"duration"`
}

type RoleProvisioningFailedEvent struct {
    BaseDomainEvent
    TenantID TenantID `json:"tenant_id"`
    Error    string   `json:"error"`
    Retry    int      `json:"retry_count"`
}
```

### Enhanced gRPC Service Definitions

#### System Admin & Cross-Tenant Service

```protobuf
// proto/admin/v1/system_admin_service.proto
syntax = "proto3";

package admin.v1;

service SystemAdminService {
  // Cross-tenant operations
  rpc SwitchTenantContext(SwitchTenantContextRequest) returns (SwitchTenantContextResponse);
  rpc ListAccessibleTenants(ListAccessibleTenantsRequest) returns (ListAccessibleTenantsResponse);
  rpc GrantCrossTenantAccess(GrantCrossTenantAccessRequest) returns (GrantCrossTenantAccessResponse);
  rpc RevokeCrossTenantAccess(RevokeCrossTenantAccessRequest) returns (RevokeCrossTenantAccessResponse);

  // System admin specific operations
  rpc GetSystemMetrics(GetSystemMetricsRequest) returns (SystemMetricsResponse);
  rpc GetTenantHealth(GetTenantHealthRequest) returns (TenantHealthResponse);
}

message SwitchTenantContextRequest {
  string system_admin_user_id = 1;
  string target_tenant_id = 2;
  string current_tenant_id = 3;
}

message SwitchTenantContextResponse {
  string new_access_token = 1;
  TenantContext new_context = 2;
  repeated string available_permissions = 3;
}

message TenantContext {
  string tenant_id = 1;
  string tenant_name = 2;
  TenantType tenant_type = 3;
  repeated string user_permissions = 4;
}

enum TenantType {
  TENANT_TYPE_UNSPECIFIED = 0;
  TENANT_TYPE_SYSTEM = 1;
  TENANT_TYPE_AGENCY = 2;
}
```

#### Enhanced Role Provisioning Service

```protobuf
// proto/role/v1/role_provisioning_service.proto
syntax = "proto3";

package role.v1;

service RoleProvisioningService {
  // Template-based role provisioning
  rpc ProvisionTenantRoles(ProvisionTenantRolesRequest) returns (ProvisionTenantRolesResponse);
  rpc ValidateRoleProvisioning(ValidateRoleProvisioningRequest) returns (ValidationResult);
  rpc GetRoleTemplate(GetRoleTemplateRequest) returns (RoleTemplate);
  rpc ListRoleTemplates(ListRoleTemplatesRequest) returns (ListRoleTemplatesResponse);

  // Role provisioning status
  rpc GetProvisioningStatus(GetProvisioningStatusRequest) returns (ProvisioningStatusResponse);
  rpc RetryFailedProvisioning(RetryFailedProvisioningRequest) returns (RetryProvisioningResponse);
}

message ProvisionTenantRolesRequest {
  string tenant_id = 1;
  TenantTemplate template = 2;
  PlanType plan_type = 3;
  string request_id = 4; // Idempotency
  bool force_recreate = 5; // For retry scenarios
}

message ProvisionTenantRolesResponse {
  bool success = 1;
  repeated string role_ids = 2;
  string message = 3;
  int32 roles_created = 4;
  repeated string errors = 5;
}

message RoleTemplate {
  string id = 1;
  string name = 2;
  TenantTemplate template_type = 3;
  repeated PlanType supported_plans = 4;
  repeated RoleDefinition standard_roles = 5;
  repeated RoleDefinition customizable_roles = 6;
}

message RoleDefinition {
  string name = 1;
  string slug = 2;
  string description = 3;
  RoleCategory category = 4;
  UIProfile ui_profile = 5;
  repeated string permissions = 6;
  bool is_customizable = 7;
}

enum TenantTemplate {
  TENANT_TEMPLATE_UNSPECIFIED = 0;
  TENANT_TEMPLATE_REAL_ESTATE = 1;
  TENANT_TEMPLATE_PROPERTY_MANAGEMENT = 2;
}

enum PlanType {
  PLAN_TYPE_UNSPECIFIED = 0;
  PLAN_TYPE_STARTER = 1;
  PLAN_TYPE_PROFESSIONAL = 2;
  PLAN_TYPE_ENTERPRISE = 3;
}
```

## Implementation Strategy

### Phase 1: Fix Critical Issues (Immediate)

#### 1.1 System Tenant Creation

```sql
-- Create system tenant and update schema
ALTER TABLE tenant.organizations
ADD COLUMN tenant_type VARCHAR(20) DEFAULT 'agency'
    CHECK (tenant_type IN ('system', 'agency')),
ADD COLUMN is_system_tenant BOOLEAN DEFAULT false,
ADD COLUMN cross_tenant_access_enabled BOOLEAN DEFAULT false;

-- Create the system tenant
INSERT INTO tenant.organizations (
    id, name, slug, tenant_type, is_system_tenant,
    cross_tenant_access_enabled, status
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    'MAAGI System Administration',
    'maagi-system',
    'system',
    true,
    true,
    'active'
) ON CONFLICT (id) DO NOTHING;
```

#### 1.2 Role Template Service (gRPC)

```go
type RoleTemplateService struct {
    grpcClient rolepb.RoleProvisioningServiceClient
    templates  map[string]*RoleTemplate
    logger     domain.Logger
}

// Use gRPC for role provisioning
func (s *RoleTemplateService) ProvisionRoles(ctx context.Context, tenantID domain.ID, template string, planType string) error {
    resp, err := s.grpcClient.ProvisionTenantRoles(ctx, &rolepb.ProvisionTenantRolesRequest{
        TenantId: tenantID.String(),
        Template: convertToProtoTemplate(template),
        PlanType: convertToProtoPlanType(planType),
        RequestId: uuid.New().String(),
    })

    if err != nil {
        return fmt.Errorf("gRPC role provisioning failed: %w", err)
    }

    if !resp.Success {
        return fmt.Errorf("role provisioning failed: %s", resp.Message)
    }

    s.logger.Info("Roles provisioned successfully",
        domain.Field{Key: "tenant_id", Value: tenantID.String()},
        domain.Field{Key: "roles_created", Value: len(resp.RoleIds)})

    return nil
}
```

#### 1.3 Enhanced User Provisioning with gRPC

```go
func (s *UserProvisioningService) HandleTenantCreated(ctx context.Context, event *domain.TenantCreatedEvent) error {
    // For agency tenants only (system tenant doesn't need auto user creation)
    if event.TenantType == domain.TenantTypeSystem {
        return nil
    }

    // Use gRPC to check role availability
    roleClient := s.grpcClients.RoleProvisioningService

    validateResp, err := roleClient.ValidateRoleProvisioning(ctx, &rolepb.ValidateRoleProvisioningRequest{
        TenantId: event.TenantID.String(),
        RequiredRoles: []string{"agency_admin"},
    })

    if err != nil || !validateResp.IsValid {
        // Trigger role provisioning via gRPC
        _, err := roleClient.ProvisionTenantRoles(ctx, &rolepb.ProvisionTenantRolesRequest{
            TenantId: event.TenantID.String(),
            Template: convertTemplate(event.Template),
            PlanType: convertPlanType(event.PlanType),
            RequestId: uuid.New().String(),
        })

        if err != nil {
            return fmt.Errorf("failed to provision roles: %w", err)
        }

        // Wait briefly for role creation
        time.Sleep(2 * time.Second)
    }

    // Continue with user creation
    return s.createAgencyAdminUser(ctx, event)
}
```

### Phase 2: Cross-Tenant Access (Short-term)

#### 2.1 Cross-Tenant Access Control

```sql
-- Cross-tenant access table
CREATE TABLE IF NOT EXISTS user_management.cross_tenant_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    source_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    target_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    access_type VARCHAR(50) NOT NULL, -- 'full_admin', 'read_only'
    permissions JSONB,
    granted_by UUID NOT NULL REFERENCES user_management.users(id),
    granted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,

    UNIQUE(user_id, source_tenant_id, target_tenant_id)
);
```

#### 2.2 Enhanced JWT with Tenant Context

```go
type EnhancedJWTClaims struct {
    UserID           string   `json:"user_id"`
    PrimaryTenantID  string   `json:"primary_tenant_id"`
    CurrentTenantID  string   `json:"current_tenant_id"`
    TenantType       string   `json:"tenant_type"`
    IsSystemUser     bool     `json:"is_system_user"`
    CrossTenantAccess []string `json:"cross_tenant_access,omitempty"`
    Permissions      []string `json:"permissions"`
    jwt.StandardClaims
}

// gRPC service for tenant context switching
func (s *SystemAdminService) SwitchTenantContext(ctx context.Context, req *adminpb.SwitchTenantContextRequest) (*adminpb.SwitchTenantContextResponse, error) {
    // Verify user has access to target tenant
    access, err := s.crossTenantRepo.FindAccess(ctx, req.SystemAdminUserId, req.TargetTenantId)
    if err != nil || !access.IsActive {
        return nil, status.Errorf(codes.PermissionDenied, "no access to target tenant")
    }

    // Generate new JWT with target tenant context
    newClaims := EnhancedJWTClaims{
        UserID:          req.SystemAdminUserId,
        PrimaryTenantID: req.CurrentTenantId,
        CurrentTenantID: req.TargetTenantId,
        TenantType:      "system",
        IsSystemUser:    true,
    }

    token, err := s.jwtService.GenerateToken(newClaims)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to generate token")
    }

    return &adminpb.SwitchTenantContextResponse{
        NewAccessToken: token,
        NewContext: &adminpb.TenantContext{
            TenantId:   req.TargetTenantId,
            TenantType: adminpb.TenantType_TENANT_TYPE_AGENCY,
        },
    }, nil
}
```

### Phase 3: Event-Driven Self-Registration

#### 3.1 Simplified Registration Flow

```go
// Practical registration saga without over-engineering
type RegistrationOrchestrator struct {
    tenantService   *TenantService
    grpcClients     *GRPCClients
    eventBus        domain.EventBus
    logger          domain.Logger
}

func (o *RegistrationOrchestrator) ProcessRegistration(ctx context.Context, req *RegistrationRequest) error {
    correlationID := uuid.New().String()

    // Step 1: Create tenant (this triggers role provisioning via events)
    tenant, err := o.tenantService.CreateTenantExpress(ctx, TenantCreationRequest{
        Name:          req.OrganizationName,
        AdminEmail:    req.AdminEmail,
        Template:      req.Template,
        PlanType:      req.PlanType,
        Source:        "self_registration",
        CorrelationID: correlationID,
    })
    if err != nil {
        return err
    }

    // Step 2: Wait for async role provisioning (via events)
    // The TenantCreatedEvent will trigger role provisioning
    // which will then trigger user provisioning

    // Step 3: Publish registration completed event
    event := domain.NewRegistrationCompletedEvent(
        req.RegistrationID,
        tenant.ID,
        req.AdminEmail,
        correlationID,
    )

    return o.eventBus.Publish(ctx, event)
}

// Event handler for registration completion
func (h *RegistrationCompletedHandler) Handle(ctx context.Context, event *domain.RegistrationCompletedEvent) error {
    // Send welcome email via gRPC
    _, err := h.grpcClients.NotificationService.SendWelcomeEmail(ctx, &notificationpb.SendWelcomeEmailRequest{
        TenantId:      event.TenantID.String(),
        AdminEmail:    event.AdminEmail,
        CorrelationId: event.CorrelationID,
    })

    return err
}
```

#### 3.2 Event Flow with Error Handling

```go
// Enhanced event handlers with retry logic
type TenantEventHandlers struct {
    grpcClients *GRPCClients
    eventBus    domain.EventBus
    retryCount  map[string]int
    mu          sync.RWMutex
}

func (h *TenantEventHandlers) HandleTenantCreated(ctx context.Context, event *domain.TenantCreatedEvent) error {
    // Use gRPC for role provisioning
    resp, err := h.grpcClients.RoleProvisioningService.ProvisionTenantRoles(ctx, &rolepb.ProvisionTenantRolesRequest{
        TenantId: event.TenantID.String(),
        Template: convertTemplate(event.Template),
        PlanType: convertPlanType(event.PlanType),
        RequestId: uuid.New().String(),
    })

    if err != nil {
        // Publish retry event if not too many attempts
        return h.handleProvisioningFailure(ctx, event, err)
    }

    if !resp.Success {
        return h.handleProvisioningFailure(ctx, event, fmt.Errorf("provisioning failed: %s", resp.Message))
    }

    // Publish role provisioning completed event
    provisionedEvent := domain.NewRoleProvisioningCompletedEvent(
        event.TenantID,
        resp.RoleIds,
        time.Since(event.GetTimestamp()).String(),
    )

    return h.eventBus.Publish(ctx, provisionedEvent)
}

func (h *TenantEventHandlers) handleProvisioningFailure(ctx context.Context, event *domain.TenantCreatedEvent, err error) error {
    h.mu.Lock()
    retryCount := h.retryCount[event.TenantID.String()]
    h.retryCount[event.TenantID.String()] = retryCount + 1
    h.mu.Unlock()

    if retryCount < 3 {
        // Publish retry event
        retryEvent := domain.NewRoleProvisioningFailedEvent(
            event.TenantID,
            err.Error(),
            retryCount + 1,
        )
        return h.eventBus.Publish(ctx, retryEvent)
    }

    // Max retries exceeded - manual intervention required
    return fmt.Errorf("role provisioning failed after %d retries: %w", retryCount, err)
}
```

## gRPC Integration Strategy

### Practical gRPC Client Setup

```go
type GRPCClients struct {
    RoleProvisioningService rolepb.RoleProvisioningServiceClient
    SystemAdminService      adminpb.SystemAdminServiceClient
    UserService            userpb.UserServiceClient
    NotificationService    notificationpb.NotificationServiceClient
}

type GRPCClientManager struct {
    clients *GRPCClients
    config  GRPCConfig
}

func NewGRPCClientManager(config GRPCConfig) (*GRPCClientManager, error) {
    // Create connections with proper settings
    opts := []grpc.DialOption{
        grpc.WithInsecure(), // Use TLS in production
        grpc.WithKeepaliveParams(keepalive.ClientParameters{
            Time:                10 * time.Second,
            Timeout:             time.Second,
            PermitWithoutStream: true,
        }),
    }

    // Role service connection
    roleConn, err := grpc.Dial(config.RoleServiceAddress, opts...)
    if err != nil {
        return nil, err
    }

    // System admin service connection
    adminConn, err := grpc.Dial(config.SystemAdminServiceAddress, opts...)
    if err != nil {
        return nil, err
    }

    clients := &GRPCClients{
        RoleProvisioningService: rolepb.NewRoleProvisioningServiceClient(roleConn),
        SystemAdminService:      adminpb.NewSystemAdminServiceClient(adminConn),
        UserService:            userpb.NewUserServiceClient(roleConn), // Same server
        NotificationService:    notificationpb.NewNotificationServiceClient(adminConn),
    }

    return &GRPCClientManager{
        clients: clients,
        config:  config,
    }, nil
}

// Retry wrapper for gRPC calls
func (m *GRPCClientManager) WithRetry(fn func() error) error {
    var lastErr error
    for i := 0; i < 3; i++ {
        err := fn()
        if err == nil {
            return nil
        }

        lastErr = err
        if !isRetryableGRPCError(err) {
            break
        }

        time.Sleep(time.Duration(i+1) * time.Second)
    }
    return lastErr
}

func isRetryableGRPCError(err error) bool {
    if err == nil {
        return false
    }

    st, ok := status.FromError(err)
    if !ok {
        return false
    }

    switch st.Code() {
    case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
        return true
    default:
        return false
    }
}
```

### Migration Timeline

```yaml
Week 1-2: Critical Fixes
  - Create system tenant
  - Implement role template service with gRPC
  - Fix user provisioning service
  - Add retry logic for role provisioning

Week 3-4: Cross-Tenant Access
  - Implement cross-tenant access control
  - Create system admin gRPC service
  - Enhance JWT with tenant context
  - Add tenant context switching API

Week 5-6: Self-Registration Flow
  - Implement registration orchestrator
  - Add event-driven registration flow
  - Create notification handlers
  - Add comprehensive error handling

Week 7-8: Testing & Deployment
  - Integration testing
  - gRPC service testing
  - Performance testing
  - Production deployment
```

## Benefits & Recommendations

### ✅ Practical Benefits

**Immediate Problem Resolution**:
- ✅ System admins properly scoped to system tenant
- ✅ Automatic role provisioning fixes user creation failures
- ✅ Cross-tenant access enables system admin operations
- ✅ Event-driven reliability for registration flow

**Technical Improvements**:
- ✅ gRPC type safety for inter-module communication
- ✅ Better error handling and retry logic
- ✅ Proper separation of concerns
- ✅ Leverages existing NATS event infrastructure

**Scalability Gains**:
- ✅ Event-driven async processing
- ✅ gRPC performance for internal calls
- ✅ Proper tenant isolation
- ✅ Template-based role provisioning scales to thousands of tenants

### 🎯 Final Recommendations

**Phase 1 (Critical - Implement Immediately)**:
1. Create system tenant and migrate system admins
2. Implement gRPC role provisioning service
3. Fix user provisioning with proper error handling
4. Add role template system

**Phase 2 (High Priority)**:
1. Implement cross-tenant access control
2. Add system admin gRPC service
3. Enhance JWT with tenant context
4. Create tenant switching functionality

**Phase 3 (Medium Priority)**:
1. Implement event-driven self-registration
2. Add comprehensive retry and error handling
3. Create notification workflows
4. Add monitoring and metrics

### 🚫 What We're NOT Doing

- ❌ No event sourcing (unnecessary complexity)
- ❌ No CQRS (current model works fine)
- ❌ No saga orchestration framework (simple event handlers sufficient)
- ❌ No complex event store (NATS JetStream is adequate)

This approach solves the core issues while leveraging existing architecture strengths without over-engineering.


## Performance and Scalability

### Event Processing Optimization

```go
// Parallel event processing with worker pools
type EventProcessor struct {
    workerPool chan chan DomainEvent
    workers    []EventWorker
    eventQueue chan DomainEvent
}

type EventWorker struct {
    id          int
    workerPool  chan chan DomainEvent
    eventQueue  chan DomainEvent
    handlers    map[string][]EventHandler
    grpcClients *GRPCClients
}

func (w *EventWorker) Start() {
    go func() {
        for {
            w.workerPool <- w.eventQueue

            select {
            case event := <-w.eventQueue:
                w.processEvent(event)
            }
        }
    }()
}

func (w *EventWorker) processEvent(event DomainEvent) {
    handlers := w.handlers[event.GetEventType()]

    // Process handlers in parallel
    var wg sync.WaitGroup
    for _, handler := range handlers {
        wg.Add(1)
        go func(h EventHandler) {
            defer wg.Done()

            ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
            defer cancel()

            if err := h.Handle(ctx, event); err != nil {
                // Log error and potentially retry
                log.Error("Event handler failed",
                    "event_type", event.GetEventType(),
                    "handler", reflect.TypeOf(h).String(),
                    "error", err)
            }
        }(handler)
    }

    wg.Wait()
}
```

### gRPC Connection Pooling

```go
type GRPCConnectionPool struct {
    pools map[string]*connectionPool
    config GRPCConfig
}

type connectionPool struct {
    connections chan *grpc.ClientConn
    factory     func() (*grpc.ClientConn, error)
    mu          sync.RWMutex
}

func (p *connectionPool) Get() (*grpc.ClientConn, error) {
    select {
    case conn := <-p.connections:
        if conn.GetState() == connectivity.Ready {
            return conn, nil
        }
        conn.Close()
    default:
    }

    return p.factory()
}

func (p *connectionPool) Put(conn *grpc.ClientConn) {
    select {
    case p.connections <- conn:
    default:
        conn.Close()
    }
}
```

## Testing Strategy

### Event-Driven Testing

```go
// Test event processing with mock gRPC clients
func TestTenantCreationEventFlow(t *testing.T) {
    // Setup
    eventBus := NewInMemoryEventBus()
    mockRoleClient := &mockRoleProvisioningServiceClient{}
    mockUserClient := &mockUserServiceClient{}

    grpcClients := &GRPCClients{
        RoleService: mockRoleClient,
        UserService: mockUserClient,
    }

    // Register event handlers
    roleHandler := &RoleProvisioningEventHandler{grpcClient: mockRoleClient}
    userHandler := &UserProvisioningEventHandler{grpcClient: mockUserClient}

    eventBus.Subscribe("tenant.created", roleHandler)
    eventBus.Subscribe("role.provisioned", userHandler)

    // Test
    tenantCreatedEvent := &TenantCreatedEvent{
        TenantID:      NewTenantID(),
        Name:         "Test Agency",
        Template:     TenantTemplateRealEstate,
        PlanType:     PlanTypeStarter,
        AdminEmail:   "admin@test.com",
        CorrelationID: uuid.New().String(),
    }

    err := eventBus.Publish(context.Background(), tenantCreatedEvent)
    require.NoError(t, err)

    // Wait for async processing
    time.Sleep(100 * time.Millisecond)

    // Verify gRPC calls
    assert.Equal(t, 1, mockRoleClient.ProvisionTenantRolesCalls)
    assert.Equal(t, 1, mockUserClient.CreateUserCalls)
}

// Mock gRPC client for testing
type mockRoleProvisioningServiceClient struct {
    ProvisionTenantRolesCalls int
}

func (m *mockRoleProvisioningServiceClient) ProvisionTenantRoles(ctx context.Context, req *rolepb.ProvisionTenantRolesCommand, opts ...grpc.CallOption) (*rolepb.ProvisionTenantRolesResponse, error) {
    m.ProvisionTenantRolesCalls++
    return &rolepb.ProvisionTenantRolesResponse{
        Success: true,
        RoleIds: []string{"role1", "role2", "role3"},
    }, nil
}
```

### Integration Testing with gRPC

```go
func TestGRPCRoleProvisioningIntegration(t *testing.T) {
    // Start gRPC test server
    server := grpc.NewServer()
    roleService := &testRoleProvisioningService{}
    rolepb.RegisterRoleProvisioningServiceServer(server, roleService)

    lis, err := net.Listen("tcp", ":0")
    require.NoError(t, err)

    go server.Serve(lis)
    defer server.Stop()

    // Create client
    conn, err := grpc.Dial(lis.Addr().String(), grpc.WithInsecure())
    require.NoError(t, err)
    defer conn.Close()

    client := rolepb.NewRoleProvisioningServiceClient(conn)

    // Test role provisioning
    resp, err := client.ProvisionTenantRoles(context.Background(), &rolepb.ProvisionTenantRolesCommand{
        TenantId:  "tenant-123",
        Template:  rolepb.TenantTemplate_TENANT_TEMPLATE_REAL_ESTATE,
        PlanType:  rolepb.PlanType_PLAN_TYPE_STARTER,
        RequestId: uuid.New().String(),
    })

    require.NoError(t, err)
    assert.True(t, resp.Success)
    assert.Len(t, resp.RoleIds, 7) // Expected roles for real-estate starter
}
```

## Monitoring and Observability

### Event Metrics

```go
type EventMetrics struct {
    eventsPublished    prometheus.CounterVec
    eventsProcessed    prometheus.CounterVec
    eventProcessingTime prometheus.HistogramVec
    grpcCallDuration   prometheus.HistogramVec
    sagaStepDuration   prometheus.HistogramVec
}

func (m *EventMetrics) RecordEventPublished(eventType string) {
    m.eventsPublished.WithLabelValues(eventType).Inc()
}

func (m *EventMetrics) RecordEventProcessed(eventType, handler string, duration time.Duration) {
    m.eventsProcessed.WithLabelValues(eventType, handler).Inc()
    m.eventProcessingTime.WithLabelValues(eventType, handler).Observe(duration.Seconds())
}

func (m *EventMetrics) RecordGRPCCall(service, method string, duration time.Duration) {
    m.grpcCallDuration.WithLabelValues(service, method).Observe(duration.Seconds())
}
```

### Distributed Tracing

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

type TracedEventHandler struct {
    handler EventHandler
    tracer  trace.Tracer
}

func (h *TracedEventHandler) Handle(ctx context.Context, event DomainEvent) error {
    ctx, span := h.tracer.Start(ctx, fmt.Sprintf("handle_%s", event.GetEventType()))
    defer span.End()

    span.SetAttributes(
        attribute.String("event.type", event.GetEventType()),
        attribute.String("event.id", event.GetEventID().String()),
        attribute.String("aggregate.id", event.GetAggregateID().String()),
    )

    err := h.handler.Handle(ctx, event)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
    }

    return err
}

// gRPC interceptor for tracing
func TracingUnaryInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        tracer := otel.Tracer("grpc-server")
        ctx, span := tracer.Start(ctx, info.FullMethod)
        defer span.End()

        resp, err := handler(ctx, req)
        if err != nil {
            span.RecordError(err)
            span.SetStatus(codes.Error, err.Error())
        }

        return resp, err
    }
}
```

## Frontend Integration

### Overview

The frontend at `frontend/maagi-ui` interacts with the proposed backend changes through **REST APIs only**. gRPC is used exclusively for **internal backend-to-backend communication**. The frontend already has infrastructure in place that supports most of the proposed features.

### Current Frontend Architecture

The frontend has existing support for:

1. **Tenant Context Management** (`stores/tenant.ts`):
   - `switchTenant()` function for tenant switching
   - `loadTenantContext()` for loading tenant data
   - State management: `currentTenant`, `availableTenants`, `canSwitchTenant`

2. **User Context with Role Support** (`composables/useUserContext.ts`):
   - Role category detection (SYSTEM, AGENCY, EXTERNAL, SERVICE)
   - Support for `primaryRole` and multiple roles per user
   - Organization context determination

3. **Auth Store** (`stores/auth.ts`):
   - JWT token management with refresh capabilities
   - User session tracking
   - Support for both legacy and enhanced user formats

4. **Role-Based UI Components**:
   - 7 UI profiles (ADMIN_DASHBOARD, AGENCY_DASHBOARD, PROPERTY_DASHBOARD, etc.)
   - Permission-based component rendering via `PermissionGuard.vue`
   - Adaptive navigation based on user roles

### Frontend-Backend Integration Pattern

```
┌─────────────────────────────────────────────────────────────┐
│                     Frontend (Vue.js)                       │
│  - TenantStore: Tenant switching and context               │
│  - AuthStore: JWT and session management                   │
│  - UserContext Composables: Role-based UI logic            │
└────────────────────────┬────────────────────────────────────┘
                         │
                         │ HTTP/REST API Calls
                         │ (/api/v1/*)
                         ▼
┌─────────────────────────────────────────────────────────────┐
│              Backend REST API Layer (Gin)                   │
│  - HTTP Handlers (interfaces/http/)                        │
│  - JWT Middleware with tenant context extraction           │
│  - Request validation and transformation                   │
└────────────────────────┬────────────────────────────────────┘
                         │
                         │ Internal gRPC Calls
                         │ (Type-safe, high performance)
                         ▼
┌─────────────────────────────────────────────────────────────┐
│              gRPC Services (Internal Only)                  │
│  - SystemAdminService: Cross-tenant operations             │
│  - RoleProvisioningService: Template-based provisioning    │
│  - UserService: User management operations                 │
└────────────────────────┬────────────────────────────────────┘
                         │
                         │ Domain Events (NATS)
                         │ (Async event-driven flow)
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                Event Handlers & Orchestration               │
│  - TenantCreatedEvent → Role provisioning                  │
│  - RoleProvisioningCompleted → User creation               │
│  - RegistrationCompleted → Notification sending            │
└─────────────────────────────────────────────────────────────┘
```

### Required Frontend Changes

#### 1. Enhanced JWT Claims Interface

**File: `frontend/maagi-ui/src/types/auth.ts`**

```typescript
// Add to existing auth types
export interface EnhancedJWTClaims {
  user_id: string
  primary_tenant_id: string        // User's home tenant
  current_tenant_id: string        // Active tenant context (NEW)
  tenant_type: 'system' | 'agency' // Tenant classification (NEW)
  is_system_user: boolean          // System admin flag (NEW)
  cross_tenant_access: string[]    // Accessible tenant IDs (NEW)
  permissions: string[]
  exp: number
  iat: number
}
```

#### 2. System Admin API Service

**File: `frontend/maagi-ui/src/services/systemAdminApi.ts` (NEW)**

```typescript
import { apiClient } from './apiClient'

export interface TenantSwitchResponse {
  newToken: string
  newContext: {
    tenantId: string
    tenantName: string
    tenantType: 'system' | 'agency'
    availablePermissions: string[]
  }
}

export const systemAdminApi = {
  /**
   * Switch tenant context for system administrators
   * Backend uses gRPC SystemAdminService internally
   */
  async switchTenantContext(targetTenantId: string): Promise<TenantSwitchResponse> {
    const response = await apiClient.post('/api/v1/system-admin/switch-tenant', {
      target_tenant_id: targetTenantId
    })

    return {
      newToken: response.data.new_access_token,
      newContext: {
        tenantId: response.data.new_context.tenant_id,
        tenantName: response.data.new_context.tenant_name,
        tenantType: response.data.new_context.tenant_type,
        availablePermissions: response.data.available_permissions
      }
    }
  },

  /**
   * List all tenants accessible to system admin
   */
  async listAccessibleTenants() {
    const response = await apiClient.get('/api/v1/system-admin/accessible-tenants')
    return response.data.tenants
  },

  /**
   * Get platform-wide system metrics
   */
  async getSystemMetrics() {
    const response = await apiClient.get('/api/v1/system-admin/metrics')
    return response.data
  }
}
```

#### 3. Self-Registration API

**File: `frontend/maagi-ui/src/services/registrationApi.ts` (NEW)**

```typescript
export interface SelfRegistrationRequest {
  organizationName: string
  adminEmail: string
  adminFirstName: string
  adminLastName: string
  planType: 'starter' | 'professional' | 'enterprise'
  template: 'real_estate' | 'property_management'
  password: string
}

export interface RegistrationStatus {
  status: 'pending' | 'roles_provisioned' | 'user_created' | 'complete' | 'failed'
  progressPercent: number
  message: string
  tenantId?: string
  loginUrl?: string
}

export const registrationApi = {
  /**
   * Register new agency with self-service onboarding
   * Backend handles async event-driven provisioning
   */
  async registerAgency(request: SelfRegistrationRequest) {
    const response = await apiClient.post('/api/v1/registration/agency', {
      organization_name: request.organizationName,
      admin_email: request.adminEmail,
      admin_first_name: request.adminFirstName,
      admin_last_name: request.adminLastName,
      plan_type: request.planType,
      template: request.template,
      password: request.password
    })

    return {
      registrationId: response.data.registration_id,
      tenantId: response.data.tenant_id,
      status: response.data.status,
      loginUrl: response.data.login_url
    }
  },

  /**
   * Poll for registration completion status
   * Monitors async event-driven provisioning flow
   */
  async checkRegistrationStatus(registrationId: string): Promise<RegistrationStatus> {
    const response = await apiClient.get(`/api/v1/registration/status/${registrationId}`)

    return {
      status: response.data.status,
      progressPercent: response.data.progress_percent,
      message: response.data.message,
      tenantId: response.data.tenant_id,
      loginUrl: response.data.login_url
    }
  }
}
```

#### 4. Enhanced Tenant Store

**File: `frontend/maagi-ui/src/stores/tenant.ts` (UPDATE)**

```typescript
// Update switchTenant() method to handle system admin cross-tenant access
async function switchTenant(tenantId: string): Promise<void> {
  isLoading.value = true
  try {
    const authStore = useAuthStore()

    // Check if user is system admin with cross-tenant access
    if (authStore.isSystemUser && authStore.hasCrossTenantAccess) {
      // Use system admin API for cross-tenant context switching
      const { newToken, newContext } = await systemAdminApi.switchTenantContext(tenantId)

      // Update auth token with new tenant context
      await authStore.updateAccessToken(newToken)

      // Update current tenant
      currentTenant.value = await TenantService.getTenant(tenantId)

      console.log(`System admin switched to tenant: ${newContext.tenantName}`)
    } else {
      // Regular tenant switch (agency users within their tenant scope)
      await TenantService.switchTenant(tenantId)
      await loadTenantContext()
    }

    // Apply tenant-specific branding
    applyTenantBranding()

  } catch (error) {
    console.error('Failed to switch tenant:', error)
    throw error
  } finally {
    isLoading.value = false
  }
}
```

#### 5. Registration Progress Component

**File: `frontend/maagi-ui/src/components/RegistrationProgress.vue` (NEW)**

```vue
<template>
  <div class="registration-progress">
    <div class="progress-steps">
      <div :class="['step', { active: isActive('pending'), complete: isComplete('pending') }]">
        <div class="step-icon">
          <span v-if="isComplete('pending')">✓</span>
          <span v-else>⏳</span>
        </div>
        <div class="step-label">Creating tenant</div>
      </div>

      <div :class="['step', { active: isActive('roles_provisioned'), complete: isComplete('roles_provisioned') }]">
        <div class="step-icon">
          <span v-if="isComplete('roles_provisioned')">✓</span>
          <span v-else>⏳</span>
        </div>
        <div class="step-label">Provisioning roles</div>
      </div>

      <div :class="['step', { active: isActive('user_created'), complete: isComplete('user_created') }]">
        <div class="step-icon">
          <span v-if="isComplete('user_created')">✓</span>
          <span v-else>⏳</span>
        </div>
        <div class="step-label">Creating admin user</div>
      </div>

      <div :class="['step', { active: isActive('complete'), complete: isComplete('complete') }]">
        <div class="step-icon">
          <span v-if="status === 'complete'">✅</span>
          <span v-else>⏳</span>
        </div>
        <div class="step-label">Finalizing setup</div>
      </div>
    </div>

    <div v-if="status === 'failed'" class="error-message">
      ❌ Registration failed: {{ message }}
      <p>Please contact support for assistance.</p>
    </div>

    <div class="progress-bar">
      <div class="progress-fill" :style="{ width: `${progressPercent}%` }"></div>
    </div>

    <div class="progress-text">{{ message }}</div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: 'pending' | 'roles_provisioned' | 'user_created' | 'complete' | 'failed'
  progressPercent: number
  message: string
}>()

const statusOrder = ['pending', 'roles_provisioned', 'user_created', 'complete']

const isActive = (step: string) => {
  return props.status === step
}

const isComplete = (step: string) => {
  const currentIndex = statusOrder.indexOf(props.status)
  const stepIndex = statusOrder.indexOf(step)
  return currentIndex > stepIndex
}
</script>
```

### Event-Driven Flow from Frontend Perspective

The frontend initiates self-registration and polls for status. The backend handles the async event flow:

```
1. Frontend → POST /api/v1/registration/agency
   ↓
2. Backend → Creates tenant (TenantCreatedEvent emitted)
   ↓
3. Backend → Event triggers role provisioning (gRPC RoleProvisioningService)
   ↓
4. Backend → RoleProvisioningCompleted event emitted
   ↓
5. Backend → Event triggers user creation (gRPC UserService)
   ↓
6. Backend → UserCreated event emitted
   ↓
7. Backend → RegistrationCompleted event emitted
   ↓
8. Frontend ← GET /api/v1/registration/status/{id} returns 'complete'
```

**Key Point**: The frontend doesn't need to understand the event-driven architecture. It simply:
- Makes a registration API call
- Polls for status updates
- Displays progress to the user
- Redirects when complete

### Summary of Frontend Changes

| Component | Type | Complexity | Lines of Code |
|-----------|------|------------|---------------|
| `types/auth.ts` | Update | Low | ~15 |
| `services/systemAdminApi.ts` | New | Low | ~50 |
| `services/registrationApi.ts` | New | Low | ~60 |
| `stores/tenant.ts` | Update | Medium | ~30 |
| `stores/auth.ts` | Update | Low | ~20 |
| `components/RegistrationProgress.vue` | New | Medium | ~100 |
| `views/SelfRegistration.vue` | New | Medium | ~200 |

**Total Estimated Effort**: 2-3 days for a frontend developer

### Backward Compatibility

All frontend changes are **additive and backward-compatible**:
- ✅ Existing tenant switching still works for agency users
- ✅ Legacy user format continues to be supported
- ✅ Current authentication flow remains unchanged
- ✅ No breaking changes to existing components
- ✅ New features are opt-in via system admin roles

### Testing Strategy

**Frontend Integration Tests**:
```typescript
describe('System Admin Tenant Switching', () => {
  it('should switch tenant context and update JWT', async () => {
    const tenantStore = useTenantStore()
    const authStore = useAuthStore()

    // Mock system admin user
    authStore.user = mockSystemAdminUser

    // Switch to target tenant
    await tenantStore.switchTenant('target-tenant-id')

    // Verify new token received
    expect(authStore.accessToken).toBeTruthy()
    expect(tenantStore.currentTenant.id).toBe('target-tenant-id')
  })
})

describe('Self-Registration Flow', () => {
  it('should register agency and poll for completion', async () => {
    const { registrationId } = await registrationApi.registerAgency({
      organizationName: 'Test Agency',
      adminEmail: 'admin@test.com',
      // ... other fields
    })

    // Poll until complete
    let status = await registrationApi.checkRegistrationStatus(registrationId)
    expect(status.status).toBe('pending')

    // Simulate async completion
    await new Promise(resolve => setTimeout(resolve, 2000))

    status = await registrationApi.checkRegistrationStatus(registrationId)
    expect(status.status).toBe('complete')
    expect(status.loginUrl).toBeTruthy()
  })
})
```

## Self-Service Agency Registration

### Overview

The self-service registration system enables potential agency customers to sign up directly without manual intervention, providing a streamlined onboarding experience that scales business growth. This system integrates seamlessly with the existing tenant provisioning infrastructure while adding public-facing registration capabilities.

### Registration Data Model

```go
// Registration request structure
type RegistrationRequest struct {
    // Organization Details
    OrganizationName     string            `json:"organization_name" validate:"required,min=2,max=100"`
    OrganizationSlug     string            `json:"organization_slug" validate:"required,slug,min=3,max=50"`
    BusinessType         string            `json:"business_type" validate:"required,oneof=real_estate property_management commercial_residential"`

    // Plan Selection
    PlanType            string             `json:"plan_type" validate:"required,oneof=starter professional enterprise"`
    TemplateType        string             `json:"template_type" validate:"required,oneof=real-estate property-management"`
    BillingPeriod       string             `json:"billing_period" validate:"required,oneof=monthly yearly"`

    // Admin User Details
    AdminFirstName      string             `json:"admin_first_name" validate:"required,min=2,max=50"`
    AdminLastName       string             `json:"admin_last_name" validate:"required,min=2,max=50"`
    AdminEmail          string             `json:"admin_email" validate:"required,email"`
    AdminPhone          string             `json:"admin_phone" validate:"required,phone"`

    // Location & Contact
    Country             string             `json:"country" validate:"required,iso3166_1_alpha2"`
    State               string             `json:"state" validate:"required_if=Country US CA,max=50"`
    City                string             `json:"city" validate:"required,max=100"`
    TimeZone            string             `json:"timezone" validate:"required,timezone"`
    PreferredLanguage   string             `json:"preferred_language" validate:"required,oneof=en fr"`

    // Business Information
    EmployeeCount       string             `json:"employee_count" validate:"required,oneof=1-5 6-25 26-100 100+"`
    PropertyCount       string             `json:"property_count" validate:"required,oneof=1-10 11-50 51-200 200+"`
    AnnualRevenue       string             `json:"annual_revenue" validate:"required,oneof=<100k 100k-1m 1m-10m 10m+"`

    // Legal & Compliance
    AgreeToTerms        bool               `json:"agree_to_terms" validate:"required,eq=true"`
    AgreeToPrivacy      bool               `json:"agree_to_privacy" validate:"required,eq=true"`
    MarketingConsent    bool               `json:"marketing_consent"`

    // Security & Anti-fraud
    IPAddress           string             `json:"-"` // Server-set
    UserAgent           string             `json:"-"` // Server-set
    ReferralSource      string             `json:"referral_source" validate:"max=100"`
    PromoCode           string             `json:"promo_code" validate:"max=20"`

    // Metadata
    UTMSource           string             `json:"utm_source" validate:"max=100"`
    UTMCampaign         string             `json:"utm_campaign" validate:"max=100"`
    UTMMedium           string             `json:"utm_medium" validate:"max=100"`
}

// Plan configuration
type PlanConfiguration struct {
    ID                  string             `json:"id"`
    Name                string             `json:"name"`
    Description         string             `json:"description"`
    PlanType            string             `json:"plan_type"`
    MonthlyPrice        decimal.Decimal    `json:"monthly_price"`
    YearlyPrice         decimal.Decimal    `json:"yearly_price"`
    Features            []PlanFeature      `json:"features"`
    Limits              PlanLimits         `json:"limits"`
    TrialDays           int                `json:"trial_days"`
    IsPublic            bool               `json:"is_public"`
    SortOrder           int                `json:"sort_order"`
}

type PlanLimits struct {
    MaxUsers            int                `json:"max_users"`
    MaxProperties       int                `json:"max_properties"`
    MaxStorageGB        int                `json:"max_storage_gb"`
    MaxAPICallsPerMonth int                `json:"max_api_calls_per_month"`
    SupportLevel        string             `json:"support_level"`
}

// Registration validation response
type ValidationResponse struct {
    Valid               bool               `json:"valid"`
    Available           bool               `json:"available"`
    Errors              []string           `json:"errors,omitempty"`
    Suggestions         []string           `json:"suggestions,omitempty"`
    Message             string             `json:"message,omitempty"`
}
```

### Registration API Endpoints

#### 1. GET /api/v1/registration/plans
Returns available subscription plans for public registration.

```go
func (h *RegistrationHandler) GetAvailablePlans(c *gin.Context) {
    plans, err := h.planService.GetPublicPlans(c.Request.Context())
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to fetch plans"})
        return
    }

    c.JSON(200, gin.H{
        "plans": plans,
        "default_plan": "starter",
        "trial_days": 14,
    })
}
```

#### 2. GET /api/v1/registration/templates
Returns available tenant templates for different business types.

#### 3. POST /api/v1/registration/validate-email
Validates email availability and format.

#### 4. POST /api/v1/registration/validate-organization
Validates organization name and domain availability.

#### 5. POST /api/v1/registration/register
Complete the registration process.

```go
func (h *RegistrationHandler) Register(c *gin.Context) {
    var req RegistrationRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request data"})
        return
    }

    // Enhanced validation
    if err := h.validationService.ValidateRegistrationRequest(c.Request.Context(), &req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // Anti-fraud checks
    if err := h.fraudService.CheckRegistration(c.Request.Context(), &req); err != nil {
        c.JSON(403, gin.H{"error": "Registration blocked"})
        return
    }

    // Start async registration process
    registrationID, err := h.registrationService.StartRegistration(c.Request.Context(), &req)
    if err != nil {
        c.JSON(500, gin.H{"error": "Registration failed"})
        return
    }

    c.JSON(202, gin.H{
        "registration_id": registrationID,
        "status": "pending",
        "message": "Registration submitted successfully. Please check your email for activation instructions.",
        "estimated_completion": "5-10 minutes",
    })
}
```

### Security & Anti-Fraud Features

#### Rate Limiting
```go
type RegistrationRateLimiter struct {
    redis    *redis.Client
    maxTries int
    window   time.Duration
}

func (r *RegistrationRateLimiter) CheckRateLimit(ctx context.Context, ipAddress string) error {
    key := fmt.Sprintf("registration_rate_limit:%s", ipAddress)

    count, err := r.redis.Incr(ctx, key).Result()
    if err != nil {
        return err
    }

    if count == 1 {
        r.redis.Expire(ctx, key, r.window)
    }

    if count > int64(r.maxTries) {
        return errors.New("rate limit exceeded")
    }

    return nil
}
```

#### Email Domain Validation
```go
type EmailValidationService struct {
    disposableEmailAPI string
    companyEmailAPI    string
}

func (e *EmailValidationService) ValidateEmail(ctx context.Context, email string) (*ValidationResponse, error) {
    result := &ValidationResponse{Valid: true, Available: true}

    // Basic format validation
    if !isValidEmailFormat(email) {
        result.Valid = false
        result.Errors = append(result.Errors, "Invalid email format")
        return result, nil
    }

    domain := extractDomain(email)

    // Check for disposable email domains
    if isDisposableEmail, err := e.checkDisposableEmail(ctx, domain); err == nil && isDisposableEmail {
        result.Valid = false
        result.Errors = append(result.Errors, "Disposable email addresses are not allowed")
        return result, nil
    }

    // Check if email already exists
    exists, err := e.userRepo.EmailExists(ctx, email)
    if err != nil {
        return nil, err
    }

    if exists {
        result.Available = false
        result.Errors = append(result.Errors, "Email address is already registered")
        return result, nil
    }

    return result, nil
}
```

#### Fraud Detection
```go
type FraudDetectionService struct {
    riskScorer     *RiskScorer
    blacklistRepo  domain.BlacklistRepository
    geoService     *GeoLocationService
}

func (f *FraudDetectionService) CheckRegistration(ctx context.Context, req *RegistrationRequest) error {
    riskScore := 0

    // Check IP reputation
    ipRisk, err := f.riskScorer.ScoreIPAddress(ctx, req.IPAddress)
    if err == nil {
        riskScore += ipRisk
    }

    // Check if IP/email is blacklisted
    isBlacklisted, err := f.blacklistRepo.IsBlacklisted(ctx, req.IPAddress, req.AdminEmail)
    if err == nil && isBlacklisted {
        return errors.New("registration blocked due to security policy")
    }

    // Geographic consistency check
    if ipLocation, err := f.geoService.GetLocation(req.IPAddress); err == nil {
        if !f.isGeoConsistent(ipLocation, req.Country) {
            riskScore += 20
        }
    }

    // Check for suspicious patterns
    if f.hasSuspiciousPatterns(req) {
        riskScore += 30
    }

    // Block if risk score too high
    if riskScore > 70 {
        return errors.New("registration blocked for security review")
    }

    return nil
}
```

### Database Schema Extensions

```sql
-- Registration tracking table (tenant schema - registration is part of tenant lifecycle)
CREATE TABLE IF NOT EXISTS tenant.registrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'expired')),
    request_data JSONB NOT NULL,
    result_data JSONB,
    ip_address INET,
    user_agent TEXT,
    fraud_score INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX idx_registrations_status_created ON tenant.registrations(status, created_at);
CREATE INDEX idx_registrations_ip_created ON tenant.registrations(ip_address, created_at);
CREATE INDEX idx_registrations_expires ON tenant.registrations(expires_at) WHERE status = 'pending';

-- Plan configurations
CREATE TABLE IF NOT EXISTS tenant.subscription_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    plan_type VARCHAR(20) NOT NULL
        CHECK (plan_type IN ('starter', 'professional', 'enterprise')),
    monthly_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    yearly_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    features JSONB NOT NULL DEFAULT '[]',
    limits JSONB NOT NULL DEFAULT '{}',
    trial_days INTEGER DEFAULT 14,
    is_public BOOLEAN DEFAULT true,
    is_active BOOLEAN DEFAULT true,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Template configurations
CREATE TABLE IF NOT EXISTS tenant.tenant_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    template_type VARCHAR(30) NOT NULL
        CHECK (template_type IN ('real-estate', 'property-management', 'commercial', 'residential')),
    role_definitions JSONB NOT NULL DEFAULT '[]',
    default_settings JSONB NOT NULL DEFAULT '{}',
    is_public BOOLEAN DEFAULT true,
    is_active BOOLEAN DEFAULT true,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### Payment Integration

#### Stripe Subscription Setup
```go
type PaymentService struct {
    stripeClient *stripe.Client
}

func (p *PaymentService) CreateSubscription(ctx context.Context, req CreateSubscriptionRequest) (string, error) {
    // For non-starter plans, create Stripe subscription
    if req.PlanType == "starter" {
        return "", nil // Free plan
    }

    plan, err := p.planService.GetPlan(ctx, req.PlanType)
    if err != nil {
        return "", err
    }

    // Create Stripe customer
    customerParams := &stripe.CustomerParams{
        Email: stripe.String(req.CustomerEmail),
        Name:  stripe.String(req.CustomerName),
        Metadata: map[string]string{
            "tenant_id": req.TenantID.String(),
            "plan_type": req.PlanType,
        },
    }

    customer, err := customer.New(customerParams)
    if err != nil {
        return "", fmt.Errorf("failed to create Stripe customer: %w", err)
    }

    // Create subscription with trial period
    subscriptionParams := &stripe.SubscriptionParams{
        Customer: stripe.String(customer.ID),
        Items: []*stripe.SubscriptionItemsParams{
            {
                Price: stripe.String(plan.StripePriceID),
            },
        },
        TrialPeriodDays: stripe.Int64(int64(plan.TrialDays)),
        Metadata: map[string]string{
            "tenant_id": req.TenantID.String(),
            "plan_type": req.PlanType,
        },
    }

    subscription, err := subscription.New(subscriptionParams)
    if err != nil {
        return "", fmt.Errorf("failed to create Stripe subscription: %w", err)
    }

    return subscription.ID, nil
}
```

## Risk Analysis

### Technical Risks

| Risk | Impact | Likelihood | Mitigation | Owner |
|------|--------|------------|------------|-------|
| Migration fails for existing tenants | High | Medium | • Backfill script<br>• Manual override<br>• Gradual rollout | Backend Team |
| System tenant creation conflicts | High | Low | • Idempotent migrations<br>• Conflict resolution | DevOps |
| Role template misconfiguration | Medium | Medium | • Validation layer<br>• Template versioning<br>• Rollback capability | Product Team |
| Cross-tenant access abuse | High | Low | • Audit logging<br>• Rate limiting<br>• MFA requirement | Security Team |
| Performance degradation | Medium | Low | • Caching layer<br>• Query optimization<br>• Load testing | Performance Team |
| Registration fraud attacks | High | Medium | • Rate limiting<br>• Fraud detection<br>• Manual review queue | Security Team |
| Payment processing failures | High | Low | • Stripe webhook retries<br>• Manual reconciliation<br>• Fallback flows | Finance Team |

### Business Risks

| Risk | Impact | Mitigation |
|------|--------|------------|
| Tenant onboarding delays | Revenue loss | Automated provisioning with fallbacks |
| System admin visibility gaps | Support inefficiency | Phased rollout with monitoring |
| Role customization limitations | Customer dissatisfaction | Flexible template system |
| Low registration conversion | Growth target miss | A/B testing, UX optimization |
| High fraud/chargeback rates | Financial loss | Multi-layered fraud detection |

## Implementation Roadmap

### Milestone Timeline

```yaml
Week 1-2: Critical Fixes
  - Role Templates Design: 3d
  - Role Provisioning Service: 4d
  - Fix User Provisioning: 2d
  - Integration Testing: 2d

Week 3-4: System Architecture
  - Database Schema Updates: 2d
  - System Tenant Creation: 2d
  - Admin Migration Service: 3d
  - Testing & Validation: 2d

Week 5-6: Cross-Tenant
  - JWT Enhancement: 2d
  - Context Switching API: 3d
  - Frontend Integration: 4d
  - E2E Testing: 3d

Week 7-8: Registration Backend
  - Registration API Design: 2d
  - Validation Services: 3d
  - Security & Anti-fraud: 2d
  - Registration Service: 3d

Week 9-10: Payment & Frontend
  - Payment Integration: 3d
  - Registration UI: 4d
  - Multi-step Form: 3d

Week 11-12: Production
  - Staging Deployment: 2d
  - Performance Testing: 2d
  - Production Rollout: 3d
  - Monitoring & Support: 5d
```

### Detailed Work Breakdown

#### Week 1-2: Foundation (40 hours)
```yaml
Backend Tasks (24h):
  - Create role template YAML configs: 4h
  - Implement RoleTemplateService: 8h
  - Integrate with tenant creation: 4h
  - Fix UserProvisioningService: 4h
  - Unit tests: 4h

Database Tasks (8h):
  - Write migration scripts: 4h
  - Test migrations: 2h
  - Backfill existing tenants: 2h

Testing (8h):
  - Integration tests: 4h
  - E2E test updates: 4h
```

#### Week 3-4: System Tenant (40 hours)
```yaml
Backend Tasks (28h):
  - System tenant creation: 4h
  - Cross-tenant access model: 8h
  - Admin migration service: 8h
  - JWT claim updates: 4h
  - API endpoint updates: 4h

Frontend Tasks (8h):
  - Tenant context service: 4h
  - UI updates for switching: 4h

Testing (4h):
  - Migration testing: 2h
  - Access control tests: 2h
```

#### Week 7-8: Self-Registration Backend (40 hours)
```yaml
API Development (24h):
  - Registration endpoints design: 4h
  - Validation services implementation: 8h
  - Self-registration service: 8h
  - Integration with existing provisioning: 4h

Security Implementation (12h):
  - Rate limiting middleware: 3h
  - Fraud detection service: 4h
  - Email validation service: 3h
  - Anti-abuse measures: 2h

Testing & Integration (4h):
  - Unit tests for registration flow: 2h
  - Integration tests: 2h
```

## Success Metrics

### Technical Metrics

| Metric | Current | Target | Measurement |
|--------|---------|--------|-------------|
| Tenant creation success rate | 60% | 99% | Event completion tracking |
| User provisioning success | 0% | 95% | Async job monitoring |
| System admin query time | N/A | <500ms | Performance monitoring |
| Role provisioning time | Manual | <2s | Service metrics |
| Cross-tenant switch time | N/A | <1s | API response time |
| Registration completion rate | N/A | 85% | Registration funnel tracking |
| Registration processing time | N/A | <10s | Async job monitoring |
| Email validation response time | N/A | <200ms | API response time |
| Fraud detection accuracy | N/A | >95% | Security monitoring |

### Business Metrics

| Metric | Current | Target | Timeline |
|--------|---------|--------|----------|
| New tenant activation time | 24-48h | <2h | 30 days |
| Support ticket reduction | Baseline | -50% | 60 days |
| System admin efficiency | Baseline | +200% | 90 days |
| Customer satisfaction | 70% | 90% | 90 days |
| Self-registration conversion rate | N/A | 25% | 60 days |
| Registration to activation time | N/A | <1h | 30 days |
| Monthly self-registered tenants | 0 | 50+ | 90 days |
| Paid plan conversion rate | N/A | 15% | 90 days |

## Monitoring & Observability

### Key Dashboards

```yaml
Tenant Provisioning Dashboard:
  - Tenant creation rate
  - Role provisioning success/failure
  - User creation success/failure
  - Average provisioning time

System Admin Operations:
  - Cross-tenant access usage
  - Context switch frequency
  - Query performance metrics
  - Audit trail visibility

Registration Funnel:
  - Form starts vs completions
  - Email validation failures
  - Fraud detection blocks
  - Plan selection distribution

Health Metrics:
  - Database connection pool
  - Event bus throughput
  - API response times
  - Error rates by component
```

### Alerting Rules

```yaml
Critical Alerts:
  - Role provisioning failure rate > 5%
  - User creation failure rate > 10%
  - System tenant unavailable
  - Database migration failures
  - Registration API unavailable
  - Payment processing failures > 2%
  - Fraud detection service down

Warning Alerts:
  - Provisioning time > 5 seconds
  - Cross-tenant query time > 1 second
  - Event processing lag > 30 seconds
  - High memory usage in services
  - Registration completion rate < 80%
  - Email validation failure rate > 10%
  - High fraud detection scores (manual review needed)
```

## Security Considerations

### Access Control Matrix

```yaml
System Tenant Users:
  Can Access:
    - Tenant list and metadata
    - Aggregate metrics
    - System configuration
    - Cross-tenant operations
    - Registration management
    - Plan configuration
    - System-wide analytics
  Cannot Access:
    - Individual tenant business data
    - User personal information
    - Financial transactions
    - Property details

Agency Tenant Users:
  Can Access:
    - Own tenant data only
    - Assigned permissions
    - Own profile management
    - Own subscription details
  Cannot Access:
    - Other tenant data
    - System configuration
    - Cross-tenant operations
    - Registration management

Public (Unauthenticated) Users:
  Can Access:
    - Registration form
    - Plan information
    - Template options
    - Email/org validation
  Cannot Access:
    - Any tenant data
    - User information
    - Internal system APIs
    - Admin functions
```

### Audit Requirements

```go
type AuditEntry struct {
    ID              uuid.UUID
    UserID          uuid.UUID
    TenantID        uuid.UUID
    TargetTenantID  *uuid.UUID // For cross-tenant operations
    Action          string
    Resource        string
    ResourceID      string
    IPAddress       string
    UserAgent       string
    Timestamp       time.Time
    Success         bool
    ErrorMessage    *string
}

// Every cross-tenant operation must be audited
func AuditCrossTenantAccess(entry AuditEntry) {
    // Store in audit log
    // Send to SIEM if configured
    // Alert on suspicious patterns
}

// Self-registration operations also require auditing
type RegistrationAuditEntry struct {
    RegistrationID  uuid.UUID
    Email          string
    IPAddress      string
    UserAgent      string
    Step           string // plan_selection, form_submission, validation, etc.
    Success        bool
    FraudScore     int
    BlockReason    *string
    Timestamp      time.Time
}

func AuditRegistrationActivity(entry RegistrationAuditEntry) {
    // Store registration audit trail
    // Monitor for fraud patterns
    // Track conversion funnel
    // Alert on security issues
}
```

## Migration Strategy

### For Existing Tenants

```go
// Backfill script for existing tenants without roles
func BackfillTenantRoles() error {
    tenants := GetTenantsWithoutRoles()

    for _, tenant := range tenants {
        template := DetermineTemplate(tenant) // Based on tenant metadata
        plan := DeterminePlan(tenant)

        err := roleTemplateService.ProvisionRoles(
            context.Background(),
            tenant.ID,
            template,
            plan,
        )

        if err != nil {
            log.Printf("Failed to backfill tenant %s: %v", tenant.ID, err)
            continue
        }

        log.Printf("Successfully backfilled roles for tenant %s", tenant.ID)
    }

    return nil
}
```

### Rollback Plan

```yaml
Phase 1 Rollback:
  - Revert role template service deployment
  - Manual role creation for affected tenants
  - Time to rollback: 15 minutes

Phase 2 Rollback:
  - Revert system tenant changes
  - Move system admins back to agency tenants
  - Time to rollback: 1 hour

Phase 3 Rollback:
  - Disable cross-tenant features
  - Revert to single-tenant access
  - Time to rollback: 30 minutes

Phase 4 Rollback:
  - Disable registration endpoints
  - Revert to manual tenant creation
  - Time to rollback: 10 minutes
```

## Comparison Matrix

### Architectural Approaches

| Approach | Pros | Cons | Recommendation |
|----------|------|------|----------------|
| **Template-Based Role Provisioning** | • Immediate fix<br>• Clean implementation<br>• Extensible<br>• Plan-based flexibility | • Storage duplication<br>• Template maintenance | ✅ **IMPLEMENT** |
| **Global Role Inheritance** | • Storage efficient<br>• Centralized updates<br>• Automatic inheritance | • Complex queries<br>• Migration difficulty<br>• Permission conflicts | ❌ Avoid |
| **Copy-on-Write Roles** | • Simple implementation<br>• Full isolation<br>• Easy customization | • Storage overhead<br>• Synchronization issues<br>• Drift potential | ❌ Avoid |
| **System Tenant Architecture** | • Clean separation<br>• Proper scoping<br>• Security compliance<br>• Scalable | • Migration complexity<br>• Frontend changes<br>• Testing overhead | ✅ **IMPLEMENT** |
| **Event-Driven gRPC Architecture** | • Type safety<br>• Performance<br>• Loose coupling<br>• Async reliability | • Learning curve<br>• Testing complexity<br>• Infrastructure overhead | ✅ **IMPLEMENT** |
| **Enhanced Async User Creation** | • Already partially done<br>• Event-driven<br>• Secure activation | • Email dependency<br>• Async complexity | ✅ **ENHANCE** |

## Conclusion

This enhanced proposal transforms the tenant/role architecture into a truly **event-driven, domain-driven system** with **gRPC-first inter-module communication**. Key benefits:

### ✅ Event-Driven Benefits
- **Loose Coupling**: Modules communicate via events, not direct calls
- **Scalability**: Parallel event processing with worker pools
- **Resilience**: Event replay and compensation patterns
- **Auditability**: Complete event history for compliance

### ✅ DDD Benefits
- **Clear Boundaries**: Bounded contexts with explicit integration
- **Rich Domain Models**: Event-sourced aggregates with business logic
- **Command Query Separation**: Optimized read/write models
- **Domain Events**: First-class business events

### ✅ gRPC Benefits
- **Type Safety**: Strongly-typed inter-module contracts
- **Performance**: Binary protocol with HTTP/2
- **Streaming**: Real-time data processing capabilities
- **Service Discovery**: Built-in load balancing and health checks

### ✅ Implementation Strategy
1. **Phase 1**: Implement event store and basic event sourcing
2. **Phase 2**: Replace direct calls with gRPC communication
3. **Phase 3**: Add CQRS read models and projections
4. **Phase 4**: Implement saga orchestration for complex workflows
5. **Phase 5**: Add advanced monitoring and observability

This architecture positions MAAGI as a truly modern, scalable SaaS platform ready for enterprise-grade multi-tenancy and rapid business growth.

<function_calls>
<invoke name="TodoWrite">
<parameter name="todos">[{"content": "Analyze current DDD and event-driven architecture patterns", "status": "completed", "activeForm": "Analyzing current DDD and event-driven architecture patterns"}, {"content": "Identify opportunities for gRPC enhancement in role/tenant provisioning", "status": "completed", "activeForm": "Identifying opportunities for gRPC enhancement in role/tenant provisioning"}, {"content": "Design event-driven registration flow with domain events", "status": "completed", "activeForm": "Designing event-driven registration flow with domain events"}, {"content": "Create enhanced proposal with DDD/gRPC improvements", "status": "completed", "activeForm": "Creating enhanced proposal with DDD/gRPC improvements"}]