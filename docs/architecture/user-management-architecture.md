# User Management Module - Architecture & Design Document

**Version**: 3.0  
**Date**: 2026-05-01  
**Status**: ð¢ ACTIVE  
**Authors**: MAAGI Architecture Team

## ð Table of Contents

1. [Executive Summary](#executive-summary)
2. [System Architecture](#system-architecture)
3. [gRPC Architecture](#grpc-architecture)
4. [Data Model & ERD](#data-model--erd)
5. [API Architecture](#api-architecture)
6. [Authentication & Authorization](#authentication--authorization)
7. [Sequence Diagrams](#sequence-diagrams)
8. [Security Architecture](#security-architecture)
9. [Multi-Tenant Architecture](#multi-tenant-architecture)
10. [Performance Considerations](#performance-considerations)
11. [Migration Strategy](#migration-strategy)

## Executive Summary

The MAAGI User Management Module implements a unified role-based access control (RBAC) system designed for multi-tenant property management operations. The system supports complex organizational hierarchies, multiple user categories (agency staff, property owners, renters), and granular permission management.

### Key Features
- **Unified Role System**: Single source of truth for roles and permissions
- **Multi-Tenant Isolation**: Complete data separation between organizations
- **Hierarchical Permissions**: Role inheritance with override capabilities
- **Multi-Property Support**: Renters can manage multiple properties
- **Flexible Onboarding**: Multiple paths for user creation and activation
- **Tenant Membership Model**: Users can belong to multiple tenants via membership table â single identity, per-tenant role assignment, no duplicate user records for new users
- **Hybrid Architecture**: gRPC for inter-module communication, REST for external APIs
- **Internal Streaming**: Server-side streaming for internal service coordination
- **Type-Safe Internal Communication**: Protocol buffer definitions for service-to-service calls

## System Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        VUE[Vue.js Application]
        MOBILE[Mobile Apps]
        WEB[Web Browser]
    end
    
    subgraph "API Gateway"
        GATEWAY[API Gateway<br/>REST Only]
        LB[Load Balancer]
    end
    
    subgraph "Protocol Layer"
        REST[REST API Server<br/>:8080]
        STREAM[Streaming Server<br/>:9091]
    end
    
    subgraph "Feature Flags & Traffic Control"
        FF[Feature Flags<br/>gRPC Traffic %]
        CB[Circuit Breaker<br/>Fallback Logic]
    end
    
    subgraph "Application Layer"
        AUTH[Auth Service<br/>gRPC + REST]
        USER[User Service<br/>gRPC + REST]
        ROLE[Role Service<br/>gRPC + REST]
        PERM[Permission Service<br/>Streaming]
        TENANT[Tenant Service<br/>gRPC + REST]
        NOTIF[Notification Service<br/>Streaming]
    end
    
    subgraph "Domain Layer"
        UDOM[User Domain]
        RDOM[Role Domain]
        PDOM[Permission Domain]
        TDOM[Tenant Domain]
    end
    
    subgraph "Infrastructure Layer"
        REPO[Repositories]
        CACHE[Redis Cache]
        QUEUE[Message Queue<br/>NATS]
        METRICS[Metrics<br/>Prometheus]
    end
    
    subgraph "Data Layer"
        PG[(PostgreSQL)]
        REDIS[(Redis)]
    end
    
    VUE --> GATEWAY
    MOBILE --> GATEWAY
    WEB --> GATEWAY
    
    GATEWAY --> REST
    LB --> REST
    
    FF --> GATEWAY
    FF --> LB
    CB --> REST
    
    REST --> USER_API
    REST --> AUTH_API
    REST --> ROLE_API
    
    USER_SVC --> UDOM
    ROLE_SVC --> RDOM
    PERM_SVC --> PDOM
    AUTH_SVC --> TDOM
    
    UDOM --> REPO
    RDOM --> REPO
    PDOM --> REPO
    TDOM --> REPO
    
    REPO --> PG
    REPO --> CACHE
    CACHE --> REDIS
    
    AUTH_SVC --> QUEUE
    USER_SVC --> QUEUE
    PERM_SVC --> METRICS
    NOTIF_SVC --> QUEUE
```

### Component Architecture

```go
// Hybrid gRPC/REST Domain Layer Structure
internal/
âââ modules/
â   âââ user/
â       âââ domain/
â       â   âââ user.go
â       â   âââ role.go
â       â   âââ permission.go
â       â   âââ tenant.go
â       âââ application/
â       â   âââ user_service.go
â       â   âââ role_service.go
â       â   âââ permission_service.go
â       â   âââ auth_service.go
â       âââ infrastructure/
â       â   âââ repositories/
â       â   âââ cache/
â       â   âââ messaging/
â       â   âââ grpc/
â       â       âââ interceptors/
â       â       âââ streaming/
â       â       âââ middleware/
â       âââ interfaces/
â           âââ http/
â           â   âââ rest_handlers.go
â           âââ grpc/
â           â   â   âââ internal_servers/
â           â   â   â   âââ user_service_server.go
â           â   â   â   âââ auth_service_server.go
â           â   â   â   âââ permission_service_server.go
â           â   â   âââ clients/
â           â   â   â   âââ property_client.go
â           â   â   â   âââ financial_client.go
â           â   â   â   âââ notification_client.go
â           â   â   âââ interceptors/
â           â   â       âââ auth_interceptor.go
â           â   â       âââ tenant_interceptor.go
â           â   â       âââ metrics_interceptor.go
â           â   âââ internal/
â           â       âââ service_registry.go
â           â       âââ connection_manager.go
```

## gRPC Architecture

### Protocol Buffer Definitions

The user management module uses strongly-typed protocol buffer definitions for type safety and code generation:

#### Core User Management Service

```proto
syntax = "proto3";

package user.v1;

option go_package = "maagi/internal/grpc/generated/user/v1;userpb";

import "google/protobuf/timestamp.proto";
import "google/protobuf/struct.proto";
import "proto/common/v1/common.proto";

// Primary User Management Service
service UserManagementService {
  // Standard CRUD Operations
  rpc CreateUser(CreateUserRequest) returns (UserProfile);
  rpc GetUser(GetUserRequest) returns (UserProfile);
  rpc UpdateUser(UpdateUserRequest) returns (UserProfile);
  rpc DeleteUser(DeleteUserRequest) returns (DeleteUserResponse);
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
  
  // Batch Operations for Performance
  rpc BatchCreateUsers(stream CreateUserRequest) returns (stream UserOperationResult);
  rpc BatchUpdateUsers(stream UpdateUserRequest) returns (stream UserOperationResult);
  
  // Role Management
  rpc AssignUserRoles(AssignRolesRequest) returns (AssignRolesResponse);
  rpc RevokeUserRoles(RevokeRolesRequest) returns (RevokeRolesResponse);
  rpc GetUserRoles(GetUserRolesRequest) returns (UserRolesResponse);
  
  // Real-time Streaming
  rpc StreamUserEvents(UserEventSubscription) returns (stream UserEvent);
  rpc StreamPermissionUpdates(PermissionSubscription) returns (stream PermissionUpdate);
  
  // Multi-Property Renter Operations
  rpc GetRenterDashboard(RenterDashboardRequest) returns (RenterDashboard);
  rpc StreamRenterUpdates(RenterSubscription) returns (stream RenterEvent);
  rpc AssignPropertyToRenter(AssignPropertyRequest) returns (AssignPropertyResponse);
  
  // Property Owner Client Management
  rpc CreatePropertyOwner(CreatePropertyOwnerRequest) returns (PropertyOwnerProfile);
  rpc AssignPropertiesToOwner(stream AssignPropertyRequest) returns (stream PropertyAssignmentResult);
  
  // Application Processing
  rpc ProcessRentalApplication(stream ApplicationUpdate) returns (stream ApplicationStatus);
}

// Enhanced Authentication Service
service AuthenticationService {
  // Standard Authentication
  rpc Login(LoginRequest) returns (AuthResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (AuthResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc Logout(LogoutRequest) returns (LogoutResponse);
  
  // Streaming Authentication for Real-time Updates
  rpc StreamAuthEvents(AuthEventSubscription) returns (stream AuthEvent);
  
  // Session Management
  rpc GetActiveSessions(GetActiveSessionsRequest) returns (ActiveSessionsResponse);
  rpc TerminateSession(TerminateSessionRequest) returns (TerminateSessionResponse);
}

// Permission Resolution Service with Streaming
service PermissionService {
  // Fast Permission Checking
  rpc CheckPermission(CheckPermissionRequest) returns (CheckPermissionResponse);
  rpc BatchCheckPermissions(BatchPermissionRequest) returns (BatchPermissionResponse);
  
  // Hierarchical Permission Resolution
  rpc ResolveUserPermissions(ResolvePermissionsRequest) returns (ResolvedPermissionsResponse);
  
  // Real-time Permission Updates
  rpc StreamPermissionChanges(PermissionStreamRequest) returns (stream PermissionChange);
  
  // Role Hierarchy Operations
  rpc GetEffectivePermissions(EffectivePermissionsRequest) returns (EffectivePermissionsResponse);
  rpc StreamRoleHierarchyUpdates(RoleHierarchySubscription) returns (stream RoleHierarchyEvent);
}
```

#### Message Definitions

```proto
// Enhanced User Profile with Multi-Property Support
message UserProfile {
  common.v1.ID id = 1;
  common.v1.ID tenant_id = 2;
  string email = 3;
  string full_name = 4;
  string phone = 5;
  UserStatus status = 6;
  
  repeated Role roles = 7;
  Department department = 8;
  
  // Renter-specific fields
  repeated RenterProperty rented_properties = 9;
  RenterSettings renter_settings = 10;
  
  // Property Owner specific fields  
  repeated PropertyOwnership owned_properties = 11;
  PropertyOwnerSettings owner_settings = 12;
  
  google.protobuf.Struct metadata = 13;
  google.protobuf.Timestamp created_at = 14;
  google.protobuf.Timestamp updated_at = 15;
  google.protobuf.Timestamp last_login = 16;
}

// Multi-Property Renter Dashboard
message RenterDashboard {
  UserProfile user = 1;
  repeated PropertySummary properties = 2;
  PaymentSummary payment_summary = 3;
  repeated MaintenanceRequest maintenance_requests = 4;
  repeated Document documents = 5;
  repeated Notification notifications = 6;
  DashboardMetrics metrics = 7;
}

message PropertySummary {
  common.v1.ID property_id = 1;
  string address = 2;
  PropertyType type = 3;
  LeaseInfo lease = 4;
  PaymentInfo next_payment = 5;
  MaintenanceStatus maintenance_status = 6;
}

// Streaming Events
message UserEvent {
  enum EventType {
    USER_CREATED = 0;
    USER_UPDATED = 1;
    USER_DELETED = 2;
    USER_ACTIVATED = 3;
    USER_DEACTIVATED = 4;
    ROLE_ASSIGNED = 5;
    ROLE_REVOKED = 6;
    PERMISSION_GRANTED = 7;
    PERMISSION_REVOKED = 8;
    PROPERTY_ASSIGNED = 9;
    PROPERTY_REMOVED = 10;
  }
  
  EventType type = 1;
  common.v1.ID user_id = 2;
  common.v1.ID tenant_id = 3;
  google.protobuf.Struct payload = 4;
  google.protobuf.Timestamp timestamp = 5;
  string triggered_by = 6;
}

message PermissionChange {
  common.v1.ID user_id = 1;
  common.v1.ID tenant_id = 2;
  string permission = 3;
  PermissionAction action = 4; // GRANTED, REVOKED, MODIFIED
  string source_role = 5;
  google.protobuf.Timestamp effective_at = 6;
}

message ApplicationStatus {
  common.v1.ID application_id = 1;
  ApplicationStage stage = 2;
  string status = 3;
  string message = 4;
  google.protobuf.Struct metadata = 5;
  google.protobuf.Timestamp updated_at = 6;
}

// Enums
enum UserStatus {
  USER_STATUS_UNSPECIFIED = 0;
  USER_STATUS_PENDING_VERIFICATION = 1;
  USER_STATUS_ACTIVE = 2;
  USER_STATUS_INACTIVE = 3;
  USER_STATUS_SUSPENDED = 4;
  USER_STATUS_DELETED = 5;
}

enum ApplicationStage {
  STAGE_SUBMITTED = 0;
  STAGE_SCREENING = 1;
  STAGE_REVIEW = 2;
  STAGE_APPROVED = 3;
  STAGE_REJECTED = 4;
  STAGE_ACCOUNT_CREATED = 5;
}
```

### Internal gRPC Server Implementation

#### Hybrid Service with Feature Flags

```go
type UserManagementServer struct {
    userpb.UnimplementedUserManagementServiceServer
    
    userService     application.UserService
    roleService     application.RoleService
    permService     application.PermissionService
    featureFlags    *config.FeatureFlags
    
    // Streaming components
    eventStream     *EventStream
    permissionStream *PermissionStream
    
    // Metrics
    metrics         *grpc_prometheus.ServerMetrics
}

// CreateUser with fallback logic
func (s *UserManagementServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserProfile, error) {
    // Extract tenant from context
    tenantID := ctx.Value("tenant_id").(string)
    
    // Validate request
    if err := s.validateCreateUserRequest(req); err != nil {
        return nil, status.Error(codes.InvalidArgument, err.Error())
    }
    
    // Create domain user
    domainUser := &domain.User{
        Email:     req.GetEmail(),
        FullName:  req.GetFullName(),
        Phone:     req.GetPhone(),
        TenantID:  tenantID,
        Status:    domain.UserStatus(req.GetStatus()),
        Roles:     s.convertRoles(req.GetRoles()),
    }
    
    // Create user through application service
    createdUser, err := s.userService.CreateUser(ctx, domainUser)
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    
    // Convert to protobuf
    pbUser := s.convertToPBUser(createdUser)
    
    // Stream user creation event
    if s.featureFlags.EnableStreaming {
        s.eventStream.PublishUserEvent(&userpb.UserEvent{
            Type:        userpb.UserEvent_USER_CREATED,
            UserId:      &common.ID{Value: createdUser.ID.String()},
            TenantId:    &common.ID{Value: tenantID},
            Payload:     s.userToStruct(createdUser),
            Timestamp:   timestamppb.Now(),
            TriggeredBy: s.getCurrentUserID(ctx),
        })
    }
    
    return pbUser, nil
}

// Streaming Permission Updates
func (s *UserManagementServer) StreamPermissionUpdates(req *userpb.PermissionSubscription, stream userpb.UserManagementService_StreamPermissionUpdatesServer) error {
    userID := req.GetUserId().GetValue()
    tenantID := req.GetTenantId().GetValue()
    
    // Validate permissions
    if !s.canAccessUser(stream.Context(), userID, tenantID) {
        return status.Error(codes.PermissionDenied, "access denied")
    }
    
    // Subscribe to permission changes
    subscription := s.permissionStream.Subscribe(userID, tenantID)
    defer s.permissionStream.Unsubscribe(userID, tenantID)
    
    for {
        select {
        case change := <-subscription.Channel:
            if err := stream.Send(change); err != nil {
                return err
            }
            
        case <-stream.Context().Done():
            return nil
            
        case <-subscription.Done:
            return status.Error(codes.Aborted, "subscription closed")
        }
    }
}

// Multi-Property Renter Dashboard
func (s *UserManagementServer) GetRenterDashboard(ctx context.Context, req *userpb.RenterDashboardRequest) (*userpb.RenterDashboard, error) {
    renterID := req.GetRenterId().GetValue()
    tenantID := ctx.Value("tenant_id").(string)
    
    // Get renter with properties
    renter, err := s.userService.GetRenterWithProperties(ctx, renterID, tenantID)
    if err != nil {
        return nil, status.Error(codes.NotFound, err.Error())
    }
    
    // Build dashboard
    dashboard := &userpb.RenterDashboard{
        User:                s.convertToPBUser(renter.User),
        Properties:          s.convertProperties(renter.Properties),
        PaymentSummary:      s.buildPaymentSummary(ctx, renterID),
        MaintenanceRequests: s.getMaintenanceRequests(ctx, renterID),
        Documents:           s.getDocuments(ctx, renterID),
        Notifications:       s.getNotifications(ctx, renterID),
        Metrics:            s.buildDashboardMetrics(ctx, renterID),
    }
    
    return dashboard, nil
}

// Batch Property Assignment
func (s *UserManagementServer) AssignPropertiesToOwner(stream userpb.UserManagementService_AssignPropertiesToOwnerServer) error {
    var results []*userpb.PropertyAssignmentResult
    
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            break
        }
        if err != nil {
            return err
        }
        
        result := &userpb.PropertyAssignmentResult{
            PropertyId: req.GetPropertyId(),
            Success:    false,
        }
        
        // Process assignment
        err = s.userService.AssignPropertyToOwner(
            stream.Context(),
            req.GetOwnerId().GetValue(),
            req.GetPropertyId().GetValue(),
        )
        
        if err != nil {
            result.Error = err.Error()
        } else {
            result.Success = true
            result.Message = "Property assigned successfully"
        }
        
        results = append(results, result)
        
        // Send intermediate result
        if err := stream.Send(result); err != nil {
            return err
        }
    }
    
    return nil
}
```

### gRPC Interceptors

#### Multi-Tenant Interceptor

```go
func TenantInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Extract tenant ID from metadata
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }
        
        tenantIDs := md.Get("x-tenant-id")
        if len(tenantIDs) == 0 {
            return nil, status.Error(codes.Unauthenticated, "missing tenant-id")
        }
        
        // Validate tenant exists and is active
        tenantService := getTenantService(ctx)
        tenant, err := tenantService.GetTenant(ctx, tenantIDs[0])
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid tenant")
        }
        
        if tenant.Status != domain.TenantStatusActive {
            return nil, status.Error(codes.PermissionDenied, "tenant inactive")
        }
        
        // Add tenant to context
        ctx = context.WithValue(ctx, "tenant_id", tenantIDs[0])
        ctx = context.WithValue(ctx, "tenant", tenant)
        
        return handler(ctx, req)
    }
}

// Streaming version
func TenantStreamInterceptor() grpc.StreamServerInterceptor {
    return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
        ctx := ss.Context()
        
        // Extract and validate tenant (same logic as above)
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return status.Error(codes.Unauthenticated, "missing metadata")
        }
        
        tenantIDs := md.Get("x-tenant-id")
        if len(tenantIDs) == 0 {
            return status.Error(codes.Unauthenticated, "missing tenant-id")
        }
        
        // Add tenant to stream context
        ctx = context.WithValue(ctx, "tenant_id", tenantIDs[0])
        wrappedStream := &TenantAwareStream{ServerStream: ss, ctx: ctx}
        
        return handler(srv, wrappedStream)
    }
}
```

#### Permission Checking Interceptor

```go
func PermissionInterceptor(permissionService application.PermissionService) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Skip auth for certain methods
        if isPublicMethod(info.FullMethod) {
            return handler(ctx, req)
        }
        
        // Extract user from JWT
        userID := ctx.Value("user_id").(string)
        tenantID := ctx.Value("tenant_id").(string)
        
        // Determine required permission from method
        permission := methodToPermission(info.FullMethod)
        if permission == "" {
            return handler(ctx, req) // No permission required
        }
        
        // Check permission with caching
        hasPermission, err := permissionService.CheckPermissionCached(ctx, userID, tenantID, permission)
        if err != nil {
            return nil, status.Error(codes.Internal, "permission check failed")
        }
        
        if !hasPermission {
            return nil, status.Error(codes.PermissionDenied, "insufficient permissions")
        }
        
        return handler(ctx, req)
    }
}

func methodToPermission(method string) string {
    permissionMap := map[string]string{
        "/user.v1.UserManagementService/CreateUser":           "users:create",
        "/user.v1.UserManagementService/UpdateUser":           "users:update", 
        "/user.v1.UserManagementService/DeleteUser":           "users:delete",
        "/user.v1.UserManagementService/ListUsers":            "users:read",
        "/user.v1.UserManagementService/AssignUserRoles":      "roles:assign",
        "/user.v1.UserManagementService/CreatePropertyOwner":  "property_owners:create",
        "/user.v1.UserManagementService/AssignPropertiesToOwner": "property_owners:manage",
    }
    
    return permissionMap[method]
}
```

### Internal Service Registry

#### Service Discovery and Connection Management

```go
type InternalServiceRegistry struct {
    connections map[string]*grpc.ClientConn
    clients     map[string]interface{}
    mu          sync.RWMutex
}

func NewInternalServiceRegistry() *InternalServiceRegistry {
    return &InternalServiceRegistry{
        connections: make(map[string]*grpc.ClientConn),
        clients:     make(map[string]interface{}),
    }
}

func (r *InternalServiceRegistry) RegisterService(serviceName, address string) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    // Create gRPC connection for internal communication
    conn, err := grpc.Dial(address,
        grpc.WithInsecure(), // Internal network, no TLS needed
        grpc.WithKeepaliveParams(keepalive.ClientParameters{
            Time:                10 * time.Second,
            Timeout:             time.Second,
            PermitWithoutStream: true,
        }),
        grpc.WithUnaryInterceptor(r.serviceClientInterceptor(serviceName)),
        grpc.WithStreamInterceptor(r.serviceStreamClientInterceptor(serviceName)),
    )
    if err != nil {
        return fmt.Errorf("failed to connect to %s: %w", serviceName, err)
    }
    
    r.connections[serviceName] = conn
    
    // Create appropriate client based on service
    switch serviceName {
    case "property-service":
        r.clients[serviceName] = propertypb.NewInternalPropertyServiceClient(conn)
    case "financial-service":
        r.clients[serviceName] = financialpb.NewInternalFinancialServiceClient(conn)
    case "notification-service":
        r.clients[serviceName] = notificationpb.NewInternalNotificationServiceClient(conn)
    }
    
    return nil
}

// Get client for inter-service communication
func (r *InternalServiceRegistry) GetPropertyClient() propertypb.InternalPropertyServiceClient {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    if client, ok := r.clients["property-service"]; ok {
        return client.(propertypb.InternalPropertyServiceClient)
    }
    return nil
}
```

### Internal Client Implementation

#### Internal Service Client

```go
type InternalUserClient struct {
    grpcClient     userinternalpb.InternalUserServiceClient
    serviceToken   string
    serviceName    string
    circuitBreaker *CircuitBreaker
}

func (c *InternalUserClient) GetUser(ctx context.Context, userID, tenantID string) (*domain.User, error) {
    if !c.circuitBreaker.Allow() {
        return nil, errors.New("circuit breaker open")
    }
    
    // Add service authentication metadata
    ctx = metadata.AppendToOutgoingContext(ctx,
        "x-service-token", c.serviceToken,
        "x-calling-service", c.serviceName,
    )
    
    req := &userinternalpb.GetUserRequest{
        UserId:   &common.ID{Value: userID},
        TenantId: &common.ID{Value: tenantID},
    }
    
    resp, err := c.grpcClient.GetUser(ctx, req)
    if err != nil {
        c.circuitBreaker.RecordFailure()
        return nil, fmt.Errorf("internal user service call failed: %w", err)
    }
    
    c.circuitBreaker.RecordSuccess()
    return c.convertFromInternalPBUser(resp), nil
}

// High-frequency permission check for other services
func (c *InternalUserClient) CheckPermission(ctx context.Context, userID, tenantID, permission, resource string) (bool, error) {
    if !c.circuitBreaker.Allow() {
        return false, errors.New("circuit breaker open")
    }
    
    ctx = metadata.AppendToOutgoingContext(ctx,
        "x-service-token", c.serviceToken,
        "x-calling-service", c.serviceName,
    )
    
    req := &userinternalpb.CheckPermissionRequest{
        UserId:     &common.ID{Value: userID},
        TenantId:   &common.ID{Value: tenantID},
        Permission: permission,
        Resource:   resource,
    }
    
    resp, err := c.grpcClient.CheckUserPermission(ctx, req)
    if err != nil {
        c.circuitBreaker.RecordFailure()
        return false, fmt.Errorf("permission check failed: %w", err)
    }
    
    c.circuitBreaker.RecordSuccess()
    return resp.GetAllowed(), nil
}

// Internal streaming for service coordination
func (c *InternalUserClient) StreamPermissions(ctx context.Context, userID, tenantID string) (<-chan *userinternalpb.PermissionChange, error) {
    ctx = metadata.AppendToOutgoingContext(ctx,
        "x-service-token", c.serviceToken,
        "x-calling-service", c.serviceName,
    )
    
    stream, err := c.grpcClient.StreamPermissionUpdates(ctx, &userinternalpb.PermissionSubscription{
        UserId:   &common.ID{Value: userID},
        TenantId: &common.ID{Value: tenantID},
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create permission stream: %w", err)
    }
    
    permissionChan := make(chan *userinternalpb.PermissionChange, 100)
    
    go func() {
        defer close(permissionChan)
        for {
            change, err := stream.Recv()
            if err == io.EOF {
                log.Debug("permission stream closed normally")
                return
            }
            if err != nil {
                log.Error("internal permission stream error", "error", err)
                return
            }
            
            select {
            case permissionChan <- change:
            case <-ctx.Done():
                log.Debug("permission stream context cancelled")
                return
            }
        }
    }()
    
    return permissionChan, nil
}
```

#### Example: Property Service Integration

```go
// Property Service using Internal User Client
type PropertyService struct {
    userClient     *InternalUserClient
    propertyRepo   repository.PropertyRepository
    eventPublisher *EventPublisher
}

// AssignPropertyToRenter - calls User Service internally
func (s *PropertyService) AssignPropertyToRenter(ctx context.Context, propertyID, renterID, tenantID string) error {
    // Validate renter exists and is active (internal gRPC call)
    renter, err := s.userClient.GetUser(ctx, renterID, tenantID)
    if err != nil {
        return fmt.Errorf("failed to validate renter: %w", err)
    }
    
    if renter.Status != domain.UserStatusActive {
        return errors.New("renter is not active")
    }
    
    // Check if renter can be assigned properties (internal gRPC call)
    canAssign, err := s.userClient.CheckPermission(ctx, renterID, tenantID, "properties:rent", propertyID)
    if err != nil {
        return fmt.Errorf("permission check failed: %w", err)
    }
    
    if !canAssign {
        return errors.New("renter cannot be assigned to this property")
    }
    
    // Assign property in property service
    if err := s.propertyRepo.AssignToRenter(ctx, propertyID, renterID); err != nil {
        return fmt.Errorf("failed to assign property: %w", err)
    }
    
    // Notify user service of assignment (internal gRPC call)
    if err := s.userClient.AssignPropertyToRenter(ctx, renterID, propertyID, tenantID); err != nil {
        // Log error but don't fail - property is already assigned
        log.Error("failed to update user service", "error", err)
    }
    
    return nil
}

// GetRenterDashboard - aggregates data from multiple internal services
func (s *PropertyService) GetRenterDashboard(ctx context.Context, renterID, tenantID string) (*domain.RenterDashboard, error) {
    // Get renter properties (internal call to user service)
    properties, err := s.userClient.GetRenterProperties(ctx, renterID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to get renter properties: %w", err)
    }
    
    // Get property details from property repository
    var propertySummaries []*domain.PropertySummary
    for _, propRef := range properties {
        prop, err := s.propertyRepo.GetByID(ctx, propRef.PropertyID)
        if err != nil {
            log.Error("failed to get property details", "property_id", propRef.PropertyID, "error", err)
            continue
        }
        
        propertySummaries = append(propertySummaries, &domain.PropertySummary{
            PropertyID: prop.ID,
            Address:    prop.Address,
            Type:       prop.Type,
            LeaseInfo:  propRef.LeaseInfo,
        })
    }
    
    return &domain.RenterDashboard{
        RenterID:   renterID,
        Properties: propertySummaries,
    }, nil
}
```

### Internal Performance Optimizations

#### Connection Pooling for Internal Services

```go
func NewInternalServiceClientPool(serviceName string, endpoints []string) (*InternalClientPool, error) {
    var clients []userinternalpb.InternalUserServiceClient
    
    for _, endpoint := range endpoints {
        // Create connection optimized for internal communication
        conn, err := grpc.Dial(endpoint,
            grpc.WithInsecure(), // Internal network - no TLS overhead
            grpc.WithKeepaliveParams(keepalive.ClientParameters{
                Time:                5 * time.Second,  // More aggressive keepalive for internal
                Timeout:             500 * time.Millisecond,
                PermitWithoutStream: true,
            }),
            grpc.WithDefaultServiceConfig(`{
                "loadBalancingPolicy": "round_robin",
                "healthCheckConfig": {
                    "serviceName": "internal-user-service"
                },
                "methodConfig": [{
                    "name": [{"service": "user.internal.v1.InternalUserService"}],
                    "retryPolicy": {
                        "maxAttempts": 3,
                        "initialBackoff": "0.1s",
                        "maxBackoff": "1s",
                        "backoffMultiplier": 2,
                        "retryableStatusCodes": ["UNAVAILABLE", "DEADLINE_EXCEEDED"]
                    }
                }]
            }`),
            grpc.WithUnaryInterceptor(internalClientInterceptor(serviceName)),
        )
        if err != nil {
            return nil, err
        }
        
        clients = append(clients, userinternalpb.NewInternalUserServiceClient(conn))
    }
    
    return &InternalClientPool{
        serviceName: serviceName,
        clients:     clients,
        current:     0,
    }, nil
}

type InternalClientPool struct {
    serviceName string
    clients     []userinternalpb.InternalUserServiceClient
    current     int32
}

func (p *InternalClientPool) GetClient() userinternalpb.InternalUserServiceClient {
    idx := atomic.AddInt32(&p.current, 1) % int32(len(p.clients))
    return p.clients[idx]
}

// Internal client interceptor for service authentication
func internalClientInterceptor(serviceName string) grpc.UnaryClientInterceptor {
    return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
        // Add service authentication metadata
        ctx = metadata.AppendToOutgoingContext(ctx,
            "x-service-token", getServiceToken(serviceName),
            "x-calling-service", serviceName,
            "x-request-id", generateRequestID(),
        )
        
        return invoker(ctx, method, req, reply, cc, opts...)
    }
}
```

## Data Model & ERD

### Entity Relationship Diagram

```mermaid
erDiagram
    TENANTS ||--o{ USERS : "belongs to"
    TENANTS ||--o{ ROLES : "defines"
    TENANTS ||--o{ DEPARTMENTS : "has"
    
    USERS ||--o{ TENANT_MEMBERSHIPS : "member of"
    TENANTS ||--o{ TENANT_MEMBERSHIPS : "has members"
    ROLES ||--o{ TENANT_MEMBERSHIPS : "assigned via"
    
    USERS ||--o{ USER_ROLES : "has"
    USERS ||--o{ USER_SESSIONS : "has"
    USERS ||--o{ AUDIT_LOGS : "generates"
    
    ROLES ||--o{ USER_ROLES : "assigned to"
    ROLES ||--o{ ROLE_PERMISSIONS : "has"
    ROLES ||--o| ROLE_HIERARCHY : "parent of"
    ROLES ||--o| ROLE_HIERARCHY : "child of"
    
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : "granted to"
    
    DEPARTMENTS ||--o{ USERS : "contains"
    DEPARTMENTS ||--o{ ROLES : "default roles"
    
    PROPERTY_OWNERS ||--|| USERS : "is a"
    RENTERS ||--|| USERS : "is a"
    
    RENTERS ||--o{ RENTER_PROPERTIES : "rents"
    PROPERTIES ||--o{ RENTER_PROPERTIES : "rented by"
    
    RENTAL_APPLICATIONS ||--o| RENTERS : "becomes"
    RENTAL_APPLICATIONS }o--|| TENANTS : "managed by"

    TENANTS {
        uuid id PK
        string name
        string slug UK
        jsonb settings
        string status
        timestamp created_at
    }
    
    USERS {
        uuid id PK
        uuid tenant_id FK
        string email UK
        string password_hash
        string full_name
        string phone
        string status
        uuid department_id FK
        jsonb metadata
        timestamp created_at
        timestamp updated_at
    }
    
    ROLES {
        uuid id PK
        uuid tenant_id FK
        string name
        string slug UK
        string category
        string ui_profile
        integer org_level
        uuid parent_role_id FK
        string department
        jsonb metadata
        boolean is_system
        timestamp created_at
    }
    
    PERMISSIONS {
        uuid id PK
        string name
        string slug UK
        string resource
        string action
        string description
        jsonb conditions
        timestamp created_at
    }
    
    USER_ROLES {
        uuid user_id FK
        uuid role_id FK
        timestamp assigned_at
        uuid assigned_by FK
        timestamp expires_at
        string pk_user_role PK
    }
    
    ROLE_PERMISSIONS {
        uuid role_id FK
        uuid permission_id FK
        boolean denied
        jsonb scope
        timestamp granted_at
        string pk_role_perm PK
    }
    
    ROLE_HIERARCHY {
        uuid id PK
        uuid parent_role_id FK
        uuid child_role_id FK
        boolean inherit_permissions
        jsonb permission_overrides
        integer max_delegation_depth
        string uk_parent_child UK
    }
    
    DEPARTMENTS {
        uuid id PK
        uuid tenant_id FK
        string name
        string slug UK
        uuid manager_role_id FK
        jsonb settings
    }
    
    PROPERTY_OWNERS {
        uuid user_id FK
        uuid managed_by FK
        string contract_status
        jsonb portfolio
    }
    
    RENTERS {
        uuid user_id FK
        string renter_status
        date first_lease_date
        jsonb preferences
    }
    
    RENTER_PROPERTIES {
        uuid renter_id FK
        uuid property_id FK
        uuid lease_id FK
        string status
        decimal rent_amount
        date start_date
        date end_date
        string pk_renter_prop PK
    }
    
    RENTAL_APPLICATIONS {
        uuid id PK
        uuid tenant_id FK
        uuid property_id FK
        jsonb applicant_info
        string status
        jsonb screening_results
        uuid reviewed_by FK
        timestamp submitted_at
    }

    TENANT_MEMBERSHIPS {
        uuid id PK
        uuid user_id FK
        uuid tenant_id FK
        uuid role_id FK
        string status
        string preferred_language
        timestamp joined_at
        uuid invited_by FK
        timestamp created_at
        timestamp updated_at
    }
```

### Database Schema

```sql
-- Schema: user_management
CREATE SCHEMA IF NOT EXISTS user_management;

-- Tenants (Organizations)
CREATE TABLE user_management.tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    settings JSONB DEFAULT '{}',
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Users
CREATE TABLE user_management.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES user_management.tenants(id),
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255),
    full_name VARCHAR(255),
    phone VARCHAR(50),
    status VARCHAR(50) DEFAULT 'pending_verification',
    department_id UUID,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_login_at TIMESTAMP,
    email_verified_at TIMESTAMP,
    UNIQUE(tenant_id, email)
);

-- Roles
CREATE TABLE user_management.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES user_management.tenants(id),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,
    ui_profile VARCHAR(50) NOT NULL,
    organization_level INTEGER DEFAULT 1,
    parent_role_id UUID REFERENCES user_management.roles(id),
    department VARCHAR(100),
    metadata JSONB DEFAULT '{}',
    is_system_role BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, slug)
);

-- Permissions
CREATE TABLE user_management.permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    conditions JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- User-Role Assignments
CREATE TABLE user_management.user_roles (
    user_id UUID REFERENCES user_management.users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP DEFAULT NOW(),
    assigned_by UUID REFERENCES user_management.users(id),
    expires_at TIMESTAMP,
    reason VARCHAR(255),
    PRIMARY KEY(user_id, role_id)
);

-- Role-Permission Assignments
CREATE TABLE user_management.role_permissions (
    role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES user_management.permissions(id) ON DELETE CASCADE,
    denied BOOLEAN DEFAULT false,
    scope JSONB DEFAULT '{}',
    granted_at TIMESTAMP DEFAULT NOW(),
    granted_by UUID REFERENCES user_management.users(id),
    PRIMARY KEY(role_id, permission_id)
);

-- Role Hierarchy
CREATE TABLE user_management.role_hierarchy (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
    child_role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
    inherit_permissions BOOLEAN DEFAULT true,
    permission_overrides JSONB DEFAULT '[]',
    can_manage_child BOOLEAN DEFAULT true,
    max_delegation_depth INTEGER DEFAULT 3,
    created_at TIMESTAMP DEFAULT NOW(),
    created_by UUID REFERENCES user_management.users(id),
    UNIQUE(parent_role_id, child_role_id)
);

-- Departments
CREATE TABLE user_management.departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES user_management.tenants(id),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    description TEXT,
    manager_role_id UUID REFERENCES user_management.roles(id),
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, slug)
);

-- Rental Applications
CREATE TABLE user_management.rental_applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES user_management.tenants(id) NOT NULL,
    property_id UUID NOT NULL,
    applicant_info JSONB NOT NULL,
    status VARCHAR(50) NOT NULL,
    screening_results JSONB,
    reviewed_by UUID REFERENCES user_management.users(id),
    created_by UUID REFERENCES user_management.users(id),
    application_type VARCHAR(50) DEFAULT 'self_submitted',
    submitted_at TIMESTAMP DEFAULT NOW(),
    reviewed_at TIMESTAMP,
    decision_notes TEXT
);

-- Renter-Property Relationships
CREATE TABLE user_management.renter_properties (
    renter_id UUID REFERENCES user_management.users(id),
    property_id UUID NOT NULL,
    tenant_id UUID REFERENCES user_management.tenants(id),
    lease_id UUID,
    status VARCHAR(50) NOT NULL,
    rent_amount DECIMAL(10,2),
    payment_schedule VARCHAR(50),
    start_date DATE,
    end_date DATE,
    assigned_at TIMESTAMP DEFAULT NOW(),
    assigned_by UUID REFERENCES user_management.users(id),
    PRIMARY KEY(renter_id, property_id, tenant_id)
);

-- Tenant Memberships (added 2026-04-28)
-- Links a user identity to multiple tenants with per-tenant role
CREATE TABLE user_management.tenant_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    role_id UUID REFERENCES user_management.roles(id),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    preferred_language VARCHAR(10) DEFAULT 'fr',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    invited_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_tenant UNIQUE (user_id, tenant_id)
);

-- Indexes for Performance
CREATE INDEX idx_users_tenant_id ON user_management.users(tenant_id);
CREATE INDEX idx_users_email ON user_management.users(email);
CREATE INDEX idx_users_status ON user_management.users(status);
CREATE INDEX idx_roles_tenant_id ON user_management.roles(tenant_id);
CREATE INDEX idx_roles_category ON user_management.roles(category);
CREATE INDEX idx_user_roles_user_id ON user_management.user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_management.user_roles(role_id);
CREATE INDEX idx_role_permissions_role_id ON user_management.role_permissions(role_id);
CREATE INDEX idx_rental_applications_tenant_id ON user_management.rental_applications(tenant_id);
CREATE INDEX idx_rental_applications_status ON user_management.rental_applications(status);
CREATE INDEX idx_renter_properties_renter_id ON user_management.renter_properties(renter_id);
CREATE INDEX idx_renter_properties_property_id ON user_management.renter_properties(property_id);
CREATE INDEX idx_tenant_memberships_user_id ON user_management.tenant_memberships(user_id);
CREATE INDEX idx_tenant_memberships_tenant_id ON user_management.tenant_memberships(tenant_id);
CREATE INDEX idx_tenant_memberships_status ON user_management.tenant_memberships(status);
```

## API Architecture

### RESTful API Design

The User Management API follows RESTful principles with consistent resource naming and HTTP methods.

#### Base URL
```
https://api.maagi.app/v1
```

#### Authentication Header
```
Authorization: Bearer <JWT_TOKEN>
```

### API Resources

#### Users Resource
```
GET    /users                 # List users (paginated, filtered)
POST   /users                 # Create new user
GET    /users/:id             # Get user details
PUT    /users/:id             # Update user
DELETE /users/:id             # Delete user (soft delete)
GET    /users/:id/roles       # Get user's roles
PUT    /users/:id/roles       # Assign roles to user
DELETE /users/:id/roles/:roleId # Remove role from user
GET    /users/:id/permissions # Get effective permissions
POST   /users/:id/activate    # Activate user account
POST   /users/:id/deactivate  # Deactivate user account
POST   /users/:id/reset-password # Reset user password
```

#### Roles Resource
```
GET    /roles                 # List all roles
POST   /roles                 # Create new role
GET    /roles/:id             # Get role details
PUT    /roles/:id             # Update role
DELETE /roles/:id             # Delete role
GET    /roles/:id/permissions # Get role permissions
PUT    /roles/:id/permissions # Update role permissions
GET    /roles/:id/users       # Get users with this role
GET    /roles/templates        # Get role templates
POST   /roles/:id/clone       # Clone existing role
```

#### Permissions Resource
```
GET    /permissions           # List all permissions
POST   /permissions           # Create new permission
GET    /permissions/:id       # Get permission details
PUT    /permissions/:id       # Update permission
DELETE /permissions/:id       # Delete permission
GET    /permissions/resources # List permission resources
GET    /permissions/actions   # List permission actions
```

#### Property Owners Resource
```
POST   /property-owners        # Create property owner
GET    /property-owners        # List property owners
GET    /property-owners/:id    # Get owner details
PUT    /property-owners/:id    # Update owner
DELETE /property-owners/:id    # Remove owner
POST   /property-owners/:id/properties # Assign properties
DELETE /property-owners/:id/properties/:propertyId # Remove property
GET    /property-owners/:id/properties # List owner's properties
POST   /property-owners/:id/invite # Send invitation
```

#### Renters Resource
```
POST   /renters                # Create renter directly
GET    /renters                # List renters
GET    /renters/:id            # Get renter details
PUT    /renters/:id            # Update renter
DELETE /renters/:id            # Deactivate renter
GET    /renters/:id/properties # List renter's properties
POST   /renters/:id/properties # Assign property to renter
DELETE /renters/:id/properties/:propertyId # Remove property
GET    /renters/:id/dashboard  # Get unified dashboard
POST   /renters/find-or-create # Find or create renter
```

#### Applications Resource
```
POST   /applications           # Submit rental application
GET    /applications           # List applications
GET    /applications/:id       # Get application details
PUT    /applications/:id       # Update application
POST   /applications/:id/approve # Approve & create user
POST   /applications/:id/reject # Reject application
POST   /applications/:id/screen # Run screening
```

#### Authentication Resource
```
POST   /auth/login            # User login
POST   /auth/logout           # User logout
POST   /auth/refresh          # Refresh JWT token
POST   /auth/register         # Self-registration
POST   /auth/verify-email     # Verify email address
POST   /auth/forgot-password  # Request password reset
POST   /auth/reset-password   # Complete password reset
GET    /auth/me               # Get current user info
```

#### Tenant Management
```
GET    /tenants               # List tenants (super admin)
POST   /tenants               # Create new tenant
GET    /tenants/:id           # Get tenant details
PUT    /tenants/:id           # Update tenant
DELETE /tenants/:id           # Delete tenant
GET    /tenants/:id/stats     # Get tenant statistics
```

## Authentication & Authorization

> **⚠️ Superseded (authorization).** See the authoritative [`authorization.md`](./authorization.md); the section below is retained for historical context.

### JWT Token Structure

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440001",
  "email": "user@example.com",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440002",
  "roles": ["property_manager", "leasing_agent"],
  "permissions": ["properties:read", "properties:create"],
  "exp": 1704067200,
  "iat": 1704063600,
  "jti": "550e8400-e29b-41d4-a716-446655440003"
}
```

### Authorization Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant G as API Gateway
    participant A as Auth Service
    participant P as Permission Service
    participant R as Resource Service
    
    C->>G: Request with JWT
    G->>G: Validate JWT signature
    G->>A: Verify token validity
    A->>A: Check token blacklist
    A->>A: Validate expiration
    A-->>G: Token valid
    G->>P: Check permissions
    P->>P: Get user roles
    P->>P: Calculate effective permissions
    P->>P: Apply role hierarchy
    P->>P: Check resource access
    P-->>G: Access granted/denied
    alt Access Granted
        G->>R: Forward request
        R-->>G: Response
        G-->>C: Success response
    else Access Denied
        G-->>C: 403 Forbidden
    end
```

## Sequence Diagrams

### User Onboarding - Agency Staff

```mermaid
sequenceDiagram
    participant AM as Agency Manager
    participant UI as Frontend
    participant API as API Gateway
    participant US as User Service
    participant RS as Role Service
    participant ES as Email Service
    participant DB as Database
    
    AM->>UI: Create new staff member
    UI->>API: POST /users
    API->>US: Create user request
    US->>US: Validate data
    US->>DB: Check existing email
    DB-->>US: Email available
    US->>DB: Create user record
    DB-->>US: User created
    US->>RS: Assign default role
    RS->>DB: Create user_role entry
    DB-->>RS: Role assigned
    RS-->>US: Success
    US->>ES: Send welcome email
    ES-->>US: Email sent
    US-->>API: User created response
    API-->>UI: Success with user data
    UI-->>AM: Staff member created
```

### Rental Application to Renter Account

```mermaid
sequenceDiagram
    participant A as Applicant
    participant UI as Frontend
    participant API as API Gateway
    participant AS as Application Service
    participant SS as Screening Service
    participant US as User Service
    participant LS as Lease Service
    participant ES as Email Service
    
    A->>UI: Submit application
    UI->>API: POST /applications
    API->>AS: Create application
    AS->>AS: Validate application
    AS->>AS: Store application
    AS-->>API: Application created
    API-->>UI: Confirmation
    
    Note over AS,SS: Screening Process
    AS->>SS: Run screening
    SS->>SS: Credit check
    SS->>SS: Background check
    SS->>SS: Reference check
    SS-->>AS: Screening results
    
    Note over AS: Manager Review
    AS->>AS: Update status: approved
    AS->>US: Create renter account
    US->>US: Check existing user
    alt User Exists
        US->>US: Add renter role
    else New User
        US->>US: Create user
        US->>US: Assign renter role
    end
    US-->>AS: User ready
    
    AS->>LS: Create lease
    LS->>LS: Generate lease
    LS-->>AS: Lease created
    
    AS->>ES: Send welcome email
    ES-->>AS: Email sent
    AS-->>API: Application approved
    API-->>UI: Success
```

### Multi-Property Renter Management

```mermaid
sequenceDiagram
    participant PM as Property Manager
    participant UI as Frontend
    participant API as API Gateway
    participant RS as Renter Service
    participant PS as Property Service
    participant LS as Lease Service
    participant DB as Database
    
    PM->>UI: Assign property to existing renter
    UI->>API: POST /renters/:id/properties
    API->>RS: Assign property request
    RS->>DB: Get renter details
    DB-->>RS: Renter data
    RS->>PS: Validate property
    PS->>DB: Check property availability
    DB-->>PS: Property available
    PS-->>RS: Property valid
    
    RS->>LS: Create lease agreement
    LS->>DB: Store lease
    DB-->>LS: Lease created
    LS-->>RS: Lease ID
    
    RS->>DB: Create renter_property record
    DB-->>RS: Relationship created
    
    RS->>RS: Update renter dashboard
    RS-->>API: Assignment successful
    API-->>UI: Property assigned
    UI-->>PM: Success confirmation
```

### Permission Hierarchy Resolution

```mermaid
sequenceDiagram
    participant C as Client
    participant PS as Permission Service
    participant RS as Role Service
    participant DB as Database
    participant Cache as Redis Cache
    
    C->>PS: Check permission for user
    PS->>Cache: Check cached permissions
    alt Cache Hit
        Cache-->>PS: Cached permissions
    else Cache Miss
        PS->>DB: Get user roles
        DB-->>PS: User roles list
        
        loop For each role
            PS->>RS: Get role permissions
            RS->>DB: Query role_permissions
            DB-->>RS: Direct permissions
            
            RS->>DB: Get parent role
            alt Has Parent
                DB-->>RS: Parent role ID
                RS->>RS: Recursively get parent permissions
            end
            
            RS-->>PS: Combined permissions
        end
        
        PS->>PS: Merge permissions
        PS->>PS: Apply denials
        PS->>PS: Apply scope filters
        
        PS->>Cache: Store in cache
        Cache-->>PS: Cached
    end
    
    PS->>PS: Evaluate permission
    PS-->>C: Grant/Deny decision
```

### Internal gRPC Streaming for Service Coordination

```mermaid
sequenceDiagram
    participant PS as Property Service
    participant UserGRPC as User gRPC Server
    participant US as User Service
    participant EventBus as Event Bus
    participant DB as Database
    
    PS->>UserGRPC: StreamPermissionUpdates(userID)
    UserGRPC->>UserGRPC: Validate service auth
    UserGRPC->>US: Subscribe to internal permission changes
    PS->>EventBus: Subscribe(userID, tenantID)
    
    Note over C,DB: Stream established - real-time updates
    
    UserGRPC-->>PS: Stream ready
    
    Note over EventBus: Role assignment happens elsewhere
    
    EventBus->>PS: Role assignment event
    PS->>DB: Get updated permissions
    DB-->>PS: New permission set
    PS->>PS: Calculate permission diff
    US->>UserGRPC: Internal permission change event
    UserGRPC-->>PS: Stream: Permission update
    
    Note over PS: Property Service updates internal cache
    
    PS->>UserGRPC: Close stream
    gRPC->>PS: Unsubscribe
    PS->>EventBus: Unsubscribe(userID, tenantID)
```

### gRPC Multi-Property Renter Dashboard

```mermaid
sequenceDiagram
    participant C as Client  
    participant UserGRPC as User gRPC Server
    participant US as User Service
    participant PS as Property Service
    participant FS as Financial Service
    participant MS as Maintenance Service
    participant Cache as Redis Cache
    
    C->>gRPC: GetRenterDashboard(renterID)
    gRPC->>gRPC: Validate tenant & permissions
    
    Note over gRPC: Parallel data fetching
    
    par Fetch User Data
        gRPC->>US: GetRenterWithProperties(renterID)
        US->>Cache: Check cached renter data
        alt Cache Miss
            US->>DB: Query renter + properties
            DB-->>US: Renter data
            US->>Cache: Cache renter data (5min TTL)
        end
        US-->>gRPC: Renter + Properties
    and Fetch Payment Data
        gRPC->>FS: GetPaymentSummary(renterID)
        FS->>DB: Query payments across properties
        DB-->>FS: Payment history
        FS-->>gRPC: Payment summary
    and Fetch Maintenance
        gRPC->>MS: GetMaintenanceRequests(renterID)
        MS->>DB: Query maintenance for all properties
        DB-->>MS: Maintenance requests
        MS-->>gRPC: Maintenance data
    end
    
    gRPC->>gRPC: Assemble dashboard
    gRPC-->>C: Complete RenterDashboard
    
    Note over C: Single gRPC call vs 4+ REST calls
```

### gRPC Application Processing Stream

```mermaid
sequenceDiagram
    participant PM as Property Manager
    participant UserGRPC as User gRPC Server
    participant AS as Application Service
    participant SS as Screening Service
    participant US as User Service
    participant NS as Notification Service
    
    PM->>gRPC: ProcessRentalApplication(stream)
    gRPC-->>PM: Stream established
    
    PM->>gRPC: Stream: Application data
    gRPC->>AS: Process application
    AS->>gRPC: Status: Received
    gRPC-->>PM: Stream: Status update
    
    AS->>SS: Start screening
    SS->>gRPC: Status: Screening started
    gRPC-->>PM: Stream: Screening update
    
    SS->>SS: Credit check (async)
    SS->>gRPC: Status: Credit complete
    gRPC-->>PM: Stream: Credit results
    
    SS->>SS: Background check (async)
    SS->>gRPC: Status: Background complete
    gRPC-->>PM: Stream: Background results
    
    PM->>gRPC: Stream: Approval decision
    gRPC->>AS: Process approval
    AS->>US: Create renter account
    US-->>AS: Account created
    AS->>gRPC: Status: Account ready
    gRPC-->>PM: Stream: Final status
    
    AS->>NS: Send welcome notification
    NS-->>AS: Notification sent
    
    gRPC->>gRPC: Close stream
    gRPC-->>PM: Stream complete
```

## Security Architecture

### Security Layers

1. **Transport Security**
   - TLS 1.3 for all API communications
   - Certificate pinning for mobile apps

2. **Authentication Security**
   - Bcrypt for password hashing (cost factor 12)
   - JWT with RS256 algorithm
   - Token rotation and blacklisting
   - Multi-factor authentication support

3. **Authorization Security**
   - Role-based access control (RBAC)
   - Resource-level permissions
   - Tenant isolation
   - Permission inheritance with explicit deny

4. **Data Security**
   - Encryption at rest (AES-256)
   - Column-level encryption for PII
   - Audit logging for all operations
   - GDPR compliance features

### Security Best Practices

```go
// Password Policy
type PasswordPolicy struct {
    MinLength       int  // 12
    RequireUpper    bool // true
    RequireLower    bool // true
    RequireNumber   bool // true
    RequireSpecial  bool // true
    PreventReuse    int  // Last 5 passwords
    MaxAge          int  // 90 days
}

// Session Management
type SessionConfig struct {
    AccessTokenTTL  time.Duration // 15 minutes
    RefreshTokenTTL time.Duration // 7 days
    MaxConcurrent   int          // 3 sessions
    IdleTimeout     time.Duration // 30 minutes
}

// Rate Limiting
type RateLimitConfig struct {
    LoginAttempts   int // 5 per 15 minutes
    APIRequests     int // 1000 per hour
    PasswordResets  int // 3 per hour
}
```

## Multi-Tenant Architecture

### Tenant Isolation Strategy

```mermaid
graph TD
    subgraph "Request Flow"
        REQ[Incoming Request]
        MW[Tenant Middleware]
        CTX[Request Context]
        SVC[Service Layer]
        REPO[Repository Layer]
    end
    
    subgraph "Data Isolation"
        DB[(Database)]
        T1[Tenant 1 Data]
        T2[Tenant 2 Data]
        T3[Tenant 3 Data]
    end
    
    REQ --> MW
    MW --> |Extract Tenant ID| CTX
    CTX --> SVC
    SVC --> REPO
    REPO --> |WHERE tenant_id = ?| DB
    DB --> T1
    DB --> T2
    DB --> T3
```

### Tenant Context Implementation

```go
// Tenant context middleware
func TenantMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract tenant from JWT
        claims := jwt.ExtractClaims(c)
        tenantID := claims["tenant_id"].(string)
        
        // Validate tenant exists and is active
        tenant, err := tenantService.Get(tenantID)
        if err != nil || tenant.Status != "active" {
            c.AbortWithStatus(http.StatusForbidden)
            return
        }
        
        // Add to context
        c.Set("tenant_id", tenantID)
        c.Set("tenant", tenant)
        c.Next()
    }
}

// Repository with automatic tenant filtering
func (r *UserRepository) FindAll(ctx context.Context) ([]User, error) {
    tenantID := ctx.Value("tenant_id").(string)
    
    query := `
        SELECT * FROM user_management.users 
        WHERE tenant_id = $1 AND deleted_at IS NULL
        ORDER BY created_at DESC
    `
    
    return r.db.Query(ctx, query, tenantID)
}
```

### Tenant Membership Model

Users can belong to multiple tenants without duplicate user records. The `user_management.tenant_memberships` table links a single user identity to N tenants with per-tenant role assignment.

#### How It Works

- `users.tenant_id` remains as the "home tenant" (where the user was first created)
- Additional tenant access is granted via membership rows
- Login discovers tenants from both user records and memberships
- Tenant switching loads the role from the membership for JWT generation
- `cross_tenant_access` for platform admins is a separate mechanism (temporary administrative access, not permanent membership)

#### Tenant Discovery Flow

```
Login (email + password):
  1. FindAllByEmail -> user records (may be 1 or more for legacy duplicates)
  2. discoverMembershipOnlyTenants -> additional tenants from memberships
  3. If multiple tenants -> show tenant selector with PreferredLanguage
  4. Selected tenant -> JWT with correct tenant_id + role

Tenant Switch (non-system user):
  Path A: loadTargetTenantUser via SECURITY DEFINER -> load duplicate user record
  Path C: FindAllByEmail repo fallback -> load user record (when RLS matches)
  Path B: find_user_memberships_by_email -> load role via lookup_role_with_permissions
  (paths tried in order, first match wins)

Tenant Switch (system admin):
  crossTenantAccessRepo -> validate grant is active and not expired
  JWT retains system admin roles, only CurrentTenantID changes
```

#### Auto-Link Provisioning

When the platform admin creates a tenant with an email that already has an active user:
1. `UserProvisioningService` detects existing user via `FindByEmailGlobal`
2. Creates a membership row instead of a duplicate user record
3. Sends a notification email (not activation email) -- "You have been added to {OrgName}"
4. User sees the new tenant in the switcher on next login

#### Auto-Link Invitation

When an agency admin invites a user who already has an active account:
1. `ValidateInvitationToken` returns `existing_user: true`
2. Frontend shows "Link Account" UI instead of registration form
3. `AcceptInvitation` creates a membership row
4. User is redirected to their dashboard with the new tenant available in the switcher

#### Frontend Behavior in Switched Context

After a membership-based tenant switch, the JWT carries the target tenant's `ui_profile` and `role`, but the `/users/me` API still returns the home tenant's user data. The frontend handles this with JWT-first overrides:

- **`uiProfile` computed** (auth store): reads `ui_profile` from JWT when `primary_tenant_id !== current_tenant_id`; falls back to `user.primaryRole.uiProfile` otherwise
- **`tenantService.getCurrentTenantContext()`**: reads `tenant_id` from JWT (not `user.tenantId`) so the switcher shows the correct tenant name
- **Sidebar navigation** (`NewFinalSidebar.vue`): role checks (`isFinancialManager`, `isPropertyOwner`, etc.) consult `authStore.uiProfile` first, preventing the home tenant's role from overriding the switched role
- **Profile-to-path mapping** (`TenantSwitcher.vue`): maps all 7 UI profiles to their correct landing page path after switch

#### Future: Full Single-Identity (Option B)

A long-term roadmap exists to remove `users.tenant_id` entirely (see `docs/proposals/user/onboarding/option-b-long-term-roadmap.md`). This would:
- Make `email` globally unique (not `(email, tenant_id)`)
- Remove `primary_role_id` from users (role is per-membership)
- Update users RLS to subquery through memberships
- Require ~110 file changes -- deferred until Option A is stable

#### SECURITY DEFINER Functions for Cross-Tenant Operations

| Function | Purpose |
|----------|---------|
| `find_user_memberships_by_email(TEXT)` | Pre-auth membership discovery (login, available tenants) |
| `lookup_role_with_permissions(UUID)` | Load role from target tenant during membership-based switch |
| `lookup_session_by_refresh_token(TEXT)` | Session lookup on public `/auth/refresh` endpoint |

## Performance Considerations

### Caching Strategy

```mermaid
graph LR
    subgraph "Cache Layers"
        L1[L1: Application Cache<br/>In-Memory]
        L2[L2: Redis Cache<br/>Distributed]
        L3[L3: Database<br/>PostgreSQL]
    end
    
    REQ[Request] --> L1
    L1 -->|Miss| L2
    L2 -->|Miss| L3
    L3 -->|Data| L2
    L2 -->|Data| L1
    L1 -->|Data| REQ
```

### Performance Optimizations

1. **Database Optimizations**
   - Composite indexes on (tenant_id, status)
   - Partial indexes for active records
   - Connection pooling (max 100 connections)
   - Read replicas for reporting

2. **Caching Strategy**
   - User permissions: 5-minute TTL
   - Role definitions: 1-hour TTL
   - Tenant settings: 30-minute TTL
   - Session data: Sliding expiration

3. **Query Optimizations**
   ```sql
   -- Optimized permission query with CTEs
   WITH RECURSIVE role_tree AS (
       SELECT r.id, r.parent_role_id, 0 as level
       FROM user_management.roles r
       JOIN user_management.user_roles ur ON ur.role_id = r.id
       WHERE ur.user_id = $1
       
       UNION ALL
       
       SELECT r.id, r.parent_role_id, rt.level + 1
       FROM user_management.roles r
       INNER JOIN role_tree rt ON r.id = rt.parent_role_id
       WHERE rt.level < 10
   )
   SELECT DISTINCT p.*
   FROM role_tree rt
   JOIN user_management.role_permissions rp ON rp.role_id = rt.id
   JOIN user_management.permissions p ON p.id = rp.permission_id
   WHERE NOT rp.denied;
   ```

## Migration Strategy

### Phase 1: Schema Migration (Week 1)
- Create new schema and tables
- Migrate existing user data
- Set up initial roles and permissions

### Phase 2: API Development (Week 2-3)
- Implement new API endpoints
- Add backward compatibility layer
- Update authentication flow

### Phase 3: Frontend Integration (Week 3-4)
- Update Vue.js components
- Implement new permission checks
- Add role management UI

### Phase 4: Testing & Validation (Week 5)
- End-to-end testing
- Performance testing
- Security audit

### Phase 5: Deployment (Week 6)
- Staged rollout
- Monitor and optimize
- Deprecate old system

### Rollback Plan
```sql
-- Backup current state
pg_dump -h localhost -U postgres -d maagi -t user_management.* > backup.sql

-- Rollback script
BEGIN;
DROP SCHEMA user_management CASCADE;
-- Restore from backup
\i backup.sql
COMMIT;
```

## Monitoring & Observability

### Key Metrics
- Authentication success/failure rates
- API response times by endpoint
- Permission check performance
- Cache hit rates
- Database query performance
- Tenant resource usage

### Logging Strategy
```json
{
  "timestamp": "2025-01-15T10:30:00Z",
  "level": "INFO",
  "service": "user-service",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "user_id": "550e8400-e29b-41d4-a716-446655440002",
  "action": "permission_check",
  "resource": "properties",
  "permission": "create",
  "result": "granted",
  "duration_ms": 45,
  "trace_id": "550e8400-e29b-41d4-a716-446655440003"
}
```

## Appendix

### A. Permission Matrix

| Resource | Actions | Roles |
|----------|---------|-------|
| users | create, read, update, delete | system_admin, agency_admin |
| roles | create, read, update, delete | system_admin, agency_admin |
| properties | create, read, update, delete | property_manager, agency_admin |
| renters | create, read, update, delete | property_manager, leasing_agent |
| applications | create, read, update, approve | property_manager, leasing_agent |
| payments | create, read, update | finance_manager, property_manager |
| maintenance | create, read, update | property_manager, works_manager |

### B. Role Categories

- **SYSTEM**: Platform-wide administration
- **AGENCY**: Agency internal roles
- **EXTERNAL**: Property owners, renters
- **SERVICE**: Vendors, contractors

### C. UI Profiles

- `admin_dashboard`: System administrators
- `agency_dashboard`: Agency staff
- `owner_portal`: Property owners
- `renter_portal`: Renters
- `vendor_portal`: Service providers

---

**Document Version**: 2.0  
**Last Updated**: 2025-09-10  
**Next Review**: 2025-10-10  
**Owner**: MAAGI Architecture Team