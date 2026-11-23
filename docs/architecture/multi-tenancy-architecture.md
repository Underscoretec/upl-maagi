# MAAGI Multi-Tenancy Architecture

## Table of Contents
- [Overview](#overview)
- [Multi-Tenancy Model](#multi-tenancy-model)
- [Architecture Components](#architecture-components)
- [Data Isolation Strategy](#data-isolation-strategy)
- [Tenant Onboarding](#tenant-onboarding)
- [Tenant Offboarding](#tenant-offboarding)
- [Security Considerations](#security-considerations)
- [Development Guidelines](#development-guidelines)
- [Monitoring and Maintenance](#monitoring-and-maintenance)

## Overview

MAAGI (Multi-Agency Aggregation and Intelligence) implements a **shared database, separate schemas** multi-tenancy model. This approach provides strong data isolation between tenants while maintaining operational efficiency and cost-effectiveness for the SaaS platform.

### Key Characteristics
- **Tenant Type**: Real estate agencies
- **Isolation Level**: Database-level isolation using tenant IDs
- **Scalability**: Horizontal scaling supported through tenant-aware queries
- **Security**: Row-level security through tenant context enforcement

## Multi-Tenancy Model

### Tenant Definition
In MAAGI, a **tenant** represents:
- A real estate agency (primary tenant type)
- An independent real estate professional
- A property management company
- A real estate franchise office

### Tenancy Levels
1. **Agency Level** (Primary)
   - Each agency is a separate tenant
   - Complete data isolation between agencies
   - Independent user management and roles

2. **User Level** (Secondary)
   - Users belong to a specific tenant
   - Can only access data within their tenant scope
   - Role-based permissions within tenant boundaries

## Architecture Components

### 1. Domain Layer Multi-Tenancy

#### Base Entity Structure
All domain entities inherit from `AggregateRoot` or `Entity` which includes tenant awareness:

```go
type Entity struct {
    ID        ID        `json:"id" gorm:"type:uuid;primary_key"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    CreatedBy ID        `json:"created_by" gorm:"type:uuid;not null"`
    UpdatedBy ID        `json:"updated_by" gorm:"type:uuid;not null"`
    TenantID  ID        `json:"tenant_id" gorm:"type:uuid;not null;index"`
}
```

#### Tenant-Aware Aggregates
```go
type AggregateRoot struct {
    Entity
    Version int           `json:"version" gorm:"default:0"`
    events  []DomainEvent `json:"-" gorm:"-"`
}

// Every aggregate root is tenant-aware
func (a *AggregateRoot) GetTenantID() ID {
    return a.Entity.TenantID
}
```

#### Domain Events
All domain events carry tenant context:

```go
type BaseDomainEvent struct {
    EventID       ID                     `json:"event_id"`
    EventType     string                 `json:"event_type"`
    AggregateID   ID                     `json:"aggregate_id"`
    AggregateType string                 `json:"aggregate_type"`
    OccurredAt    time.Time              `json:"occurred_at"`
    UserID        ID                     `json:"user_id"`
    TenantID      ID                     `json:"tenant_id"`  // Tenant context
    Payload       map[string]interface{} `json:"payload"`
    Metadata      map[string]interface{} `json:"metadata"`
}
```

### 2. Application Layer Multi-Tenancy

#### Service Layer Patterns
All application services enforce tenant boundaries:

```go
// Example from Property Service
func (s *PropertyService) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*domain.Property, error) {
    property, err := s.propertyRepo.GetByID(ctx, propertyID)
    if err != nil {
        return nil, err
    }
    
    // Tenant boundary enforcement
    if property.TenantID != tenantID {
        return nil, fmt.Errorf("property not found")
    }
    
    return property, nil
}
```

#### Repository Interfaces
All repository methods require tenant context:

```go
type PropertyRepository interface {
    GetByID(ctx context.Context, id, tenantID domain.ID) (*Property, error)
    GetByTenant(ctx context.Context, tenantID domain.ID, filters PropertyFilters) ([]*Property, error)
    GetByOwner(ctx context.Context, ownerID, tenantID domain.ID) ([]*Property, error)
}
```

### 3. Infrastructure Layer Multi-Tenancy

#### Database Schema
```sql
-- All tables include tenant_id for row-level isolation
CREATE TABLE properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    -- ... other columns
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Indexes for tenant isolation
    INDEX idx_properties_tenant (tenant_id),
    INDEX idx_properties_tenant_created (tenant_id, created_at),
    INDEX idx_properties_tenant_status (tenant_id, status)
);
```

#### Database Queries
All queries include tenant filtering:

```go
func (r *propertyRepository) GetByTenant(ctx context.Context, tenantID domain.ID, filters PropertyFilters) ([]*domain.Property, error) {
    query := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
    
    if filters.PropertyType != "" {
        query = query.Where("property_type = ?", filters.PropertyType)
    }
    
    if filters.Status != "" {
        query = query.Where("status = ?", filters.Status)
    }
    
    var properties []*domain.Property
    return properties, query.Find(&properties).Error
}
```

### 4. Presentation Layer Multi-Tenancy

#### JWT Token Structure
```json
{
  "user_id": "uuid-of-user",
  "tenant_id": "uuid-of-tenant",
  "session_id": "uuid-of-session",
  "roles": ["agency_admin", "agent"],
  "permissions": {
    "properties": ["read", "write", "delete"],
    "users": ["read", "write"]
  },
  "exp": 1234567890,
  "iat": 1234567890
}
```

#### Middleware Implementation
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract and validate JWT token
        token := extractToken(c)
        claims := validateToken(token)
        
        // Set tenant context
        c.Set("user_id", claims["user_id"])
        c.Set("tenant_id", claims["tenant_id"])
        c.Set("session_id", claims["session_id"])
        
        c.Next()
    }
}
```

## Data Isolation Strategy

### 1. Logical Separation
- **Row-Level Isolation**: Every table includes `tenant_id` column
- **Query Filtering**: All queries automatically filter by tenant
- **Index Optimization**: Composite indexes include tenant_id as first column

### 2. Physical Separation
- **Single Database**: All tenants share the same PostgreSQL database
- **Shared Schema**: Common table structure across all tenants
- **Tenant-Specific Data**: Data segregated by tenant_id values

### 3. Security Measures

#### Database Level
```sql
-- Row Level Security (future enhancement)
ALTER TABLE properties ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_policy ON properties
FOR ALL TO application_role
USING (tenant_id = current_setting('app.current_tenant')::UUID);
```

#### Application Level
- Mandatory tenant context in all service operations
- Request-level tenant validation
- Database query tenant filtering

## Tenant Onboarding

### Automated Onboarding Process

#### 1. Tenant Registration API
```http
POST /api/v1/tenants/register
Content-Type: application/json

{
  "agency_name": "ABC Real Estate",
  "admin_email": "admin@abcrealestate.com",
  "admin_first_name": "John",
  "admin_last_name": "Doe",
  "admin_password": "secure_password",
  "agency_type": "independent_agency",
  "address": {
    "street": "123 Main Street",
    "city": "Dakar",
    "region": "Dakar",
    "postal_code": "12000",
    "country": "SN"
  },
  "contact": {
    "phone": "+221771234567",
    "website": "https://abcrealestate.com"
  },
  "subscription_plan": "professional",
  "payment_method": "card"
}
```

#### 2. Onboarding Workflow

```go
type TenantOnboardingService struct {
    tenantRepo       TenantRepository
    userRepo         UserRepository
    roleRepo         RoleRepository
    subscriptionSvc  SubscriptionService
    notificationSvc  NotificationService
    eventBus         EventBus
}

func (s *TenantOnboardingService) OnboardTenant(ctx context.Context, req OnboardingRequest) (*OnboardingResponse, error) {
    // Step 1: Validate request
    if err := s.validateOnboardingRequest(req); err != nil {
        return nil, err
    }
    
    // Step 2: Create tenant
    tenant, err := s.createTenant(ctx, req)
    if err != nil {
        return nil, err
    }
    
    // Step 3: Create admin user
    adminUser, err := s.createAdminUser(ctx, tenant.ID, req)
    if err != nil {
        return nil, s.rollbackTenant(ctx, tenant.ID)
    }
    
    // Step 4: Set up default roles and permissions
    if err := s.setupDefaultRoles(ctx, tenant.ID); err != nil {
        return nil, s.rollbackTenant(ctx, tenant.ID)
    }
    
    // Step 5: Initialize subscription
    subscription, err := s.subscriptionSvc.CreateSubscription(ctx, tenant.ID, req.SubscriptionPlan)
    if err != nil {
        return nil, s.rollbackTenant(ctx, tenant.ID)
    }
    
    // Step 6: Set up default configurations
    if err := s.setupDefaultConfigurations(ctx, tenant.ID); err != nil {
        return nil, s.rollbackTenant(ctx, tenant.ID)
    }
    
    // Step 7: Send welcome notifications
    s.sendWelcomeNotifications(ctx, tenant, adminUser)
    
    // Step 8: Publish tenant created event
    s.eventBus.Publish(NewTenantCreatedEvent(tenant.ID, tenant.Name))
    
    return &OnboardingResponse{
        TenantID: tenant.ID,
        AdminUserID: adminUser.ID,
        SubscriptionID: subscription.ID,
        Status: "active",
    }, nil
}
```

#### 3. Default Setup Components

**Default Roles Created:**
- `agency_admin`: Full access to tenant resources
- `agency_manager`: Limited admin access  
- `agent`: Standard agent permissions
- `viewer`: Read-only access

**Default Configurations:**
- Notification preferences (email, SMS, in-app)
- Property listing templates
- Document templates
- System settings (timezone, currency, language)

**Default Data:**
- Property types and categories
- Standard property features
- Common listing statuses
- Default user groups

#### 4. Onboarding Validation

```go
func (s *TenantOnboardingService) validateOnboardingRequest(req OnboardingRequest) error {
    // Validate agency name uniqueness
    if exists, err := s.tenantRepo.ExistsByName(req.AgencyName); err != nil {
        return err
    } else if exists {
        return NewValidationError("agency_name", "Agency name already exists")
    }
    
    // Validate admin email uniqueness
    if exists, err := s.userRepo.ExistsByEmail(req.AdminEmail); err != nil {
        return err
    } else if exists {
        return NewValidationError("admin_email", "Email address already registered")
    }
    
    // Validate subscription plan
    if !s.subscriptionSvc.IsValidPlan(req.SubscriptionPlan) {
        return NewValidationError("subscription_plan", "Invalid subscription plan")
    }
    
    // Validate address and contact information
    return s.validateAddressAndContact(req.Address, req.Contact)
}
```

### Manual Onboarding Process

For enterprise clients or complex setups:

1. **Sales Qualification**: Enterprise sales process
2. **Contract Negotiation**: Custom terms and pricing
3. **Technical Assessment**: Integration requirements
4. **Custom Configuration**: Tailored setup
5. **Data Migration**: Import existing data
6. **Training and Support**: Dedicated onboarding specialist

## Tenant Offboarding

### Automated Offboarding Process

#### 1. Offboarding Initiation
```http
POST /api/v1/tenants/{tenant_id}/offboard
Content-Type: application/json
Authorization: Bearer {admin_token}

{
  "reason": "subscription_cancelled",
  "effective_date": "2024-01-31T23:59:59Z",
  "data_retention_period": 90,
  "export_data": true,
  "notification_contacts": [
    "admin@agency.com",
    "billing@agency.com"
  ]
}
```

#### 2. Offboarding Workflow

```go
func (s *TenantOffboardingService) OffboardTenant(ctx context.Context, tenantID domain.ID, req OffboardingRequest) error {
    // Step 1: Validate offboarding request
    if err := s.validateOffboardingRequest(tenantID, req); err != nil {
        return err
    }
    
    // Step 2: Suspend tenant operations
    if err := s.suspendTenant(ctx, tenantID); err != nil {
        return err
    }
    
    // Step 3: Export tenant data (if requested)
    if req.ExportData {
        if err := s.exportTenantData(ctx, tenantID); err != nil {
            s.logger.Error("Failed to export tenant data", "tenant_id", tenantID, "error", err)
        }
    }
    
    // Step 4: Cancel subscriptions
    if err := s.subscriptionSvc.CancelSubscription(ctx, tenantID); err != nil {
        return err
    }
    
    // Step 5: Deactivate users
    if err := s.deactivateAllUsers(ctx, tenantID); err != nil {
        return err
    }
    
    // Step 6: Schedule data deletion
    deletionDate := req.EffectiveDate.Add(time.Duration(req.DataRetentionPeriod) * 24 * time.Hour)
    if err := s.scheduleDeletion(ctx, tenantID, deletionDate); err != nil {
        return err
    }
    
    // Step 7: Send offboarding notifications
    s.sendOffboardingNotifications(ctx, tenantID, req)
    
    // Step 8: Publish tenant offboarded event
    s.eventBus.Publish(NewTenantOffboardedEvent(tenantID, req.Reason))
    
    return nil
}
```

#### 3. Data Export Process

```go
type DataExportService struct {
    propertyRepo     PropertyRepository
    userRepo         UserRepository
    documentRepo     DocumentRepository
    transactionRepo  TransactionRepository
    storageService   StorageService
}

func (s *DataExportService) ExportTenantData(ctx context.Context, tenantID domain.ID) (*ExportResult, error) {
    export := &TenantDataExport{
        TenantID:     tenantID,
        ExportedAt:   time.Now().UTC(),
        Version:      "1.0",
    }
    
    // Export properties
    properties, err := s.propertyRepo.GetAllByTenant(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    export.Properties = properties
    
    // Export users
    users, err := s.userRepo.GetAllByTenant(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    export.Users = s.sanitizeUserData(users)
    
    // Export documents
    documents, err := s.documentRepo.GetAllByTenant(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    export.Documents = documents
    
    // Export transactions
    transactions, err := s.transactionRepo.GetAllByTenant(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    export.Transactions = transactions
    
    // Generate export package
    exportPath, err := s.generateExportPackage(export)
    if err != nil {
        return nil, err
    }
    
    return &ExportResult{
        ExportPath:   exportPath,
        RecordCounts: s.calculateRecordCounts(export),
        FileSize:     s.calculateFileSize(exportPath),
    }, nil
}
```

#### 4. Data Deletion Process

```go
func (s *TenantOffboardingService) DeleteTenantData(ctx context.Context, tenantID domain.ID) error {
    // Soft delete approach - mark as deleted but retain for audit
    deletionTimestamp := time.Now().UTC()
    
    // Delete property-related data
    if err := s.propertyRepo.SoftDeleteByTenant(ctx, tenantID, deletionTimestamp); err != nil {
        return err
    }
    
    // Delete user-related data
    if err := s.userRepo.SoftDeleteByTenant(ctx, tenantID, deletionTimestamp); err != nil {
        return err
    }
    
    // Delete documents and files
    if err := s.documentRepo.SoftDeleteByTenant(ctx, tenantID, deletionTimestamp); err != nil {
        return err
    }
    
    // Delete notifications
    if err := s.notificationRepo.DeleteByTenant(ctx, tenantID); err != nil {
        return err
    }
    
    // Delete tenant record (soft delete)
    if err := s.tenantRepo.SoftDelete(ctx, tenantID, deletionTimestamp); err != nil {
        return err
    }
    
    // Schedule physical deletion (after audit period)
    physicalDeletionDate := deletionTimestamp.Add(365 * 24 * time.Hour) // 1 year retention
    return s.schedulePhysicalDeletion(ctx, tenantID, physicalDeletionDate)
}
```

## Security Considerations

### 1. Access Control
- **Authentication**: JWT-based with tenant context
- **Authorization**: Role-based with tenant boundaries
- **Permission Enforcement**: Every operation validates tenant access

### 2. Data Isolation
- **Query-Level**: All database queries include tenant filtering
- **Application-Level**: Service layer enforces tenant boundaries  
- **API-Level**: HTTP handlers validate tenant context

### 3. Security Policies

```go
// Tenant boundary validation
func (s *BaseService) ValidateTenantAccess(userTenantID, resourceTenantID domain.ID) error {
    if userTenantID != resourceTenantID {
        return NewAuthorizationError("tenant_mismatch", "Access denied to resource from different tenant")
    }
    return nil
}

// Cross-tenant operation prevention
func (s *PropertyService) TransferProperty(ctx context.Context, propertyID, fromTenantID, toTenantID, userID domain.ID) error {
    // Cross-tenant transfers require system admin privileges
    user, err := s.userService.GetUser(ctx, userID)
    if err != nil {
        return err
    }
    
    if user.UserType != domain.UserTypeSystemAdmin {
        return NewAuthorizationError("insufficient_privileges", "Cross-tenant operations require system admin privileges")
    }
    
    // Proceed with transfer...
}
```

### 4. Audit and Compliance
- **Audit Logging**: All tenant operations logged
- **Data Privacy**: GDPR/CCPA compliance
- **Data Residency**: Regional data storage options

## Development Guidelines

### 1. Entity Design
```go
// ✅ Correct - Always inherit from AggregateRoot or Entity
type Property struct {
    domain.AggregateRoot  // Includes TenantID
    Title       string
    Description string
    // ... other fields
}

// ❌ Incorrect - Missing tenant context
type Property struct {
    ID          domain.ID
    Title       string
    Description string
    // Missing TenantID
}
```

### 2. Service Implementation
```go
// ✅ Correct - Always validate tenant context
func (s *PropertyService) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*domain.Property, error) {
    property, err := s.propertyRepo.GetByID(ctx, propertyID)
    if err != nil {
        return nil, err
    }
    
    // Tenant validation
    if property.TenantID != tenantID {
        return nil, fmt.Errorf("property not found")
    }
    
    return property, nil
}

// ❌ Incorrect - No tenant validation
func (s *PropertyService) GetProperty(ctx context.Context, propertyID domain.ID) (*domain.Property, error) {
    return s.propertyRepo.GetByID(ctx, propertyID)
}
```

### 3. Repository Implementation
```go
// ✅ Correct - All queries include tenant filtering
func (r *propertyRepository) GetByOwner(ctx context.Context, ownerID, tenantID domain.ID) ([]*domain.Property, error) {
    var properties []*domain.Property
    return properties, r.db.WithContext(ctx).
        Where("owner_id = ? AND tenant_id = ?", ownerID, tenantID).
        Find(&properties).Error
}

// ❌ Incorrect - Missing tenant filtering
func (r *propertyRepository) GetByOwner(ctx context.Context, ownerID domain.ID) ([]*domain.Property, error) {
    var properties []*domain.Property
    return properties, r.db.WithContext(ctx).
        Where("owner_id = ?", ownerID).
        Find(&properties).Error
}
```

### 4. HTTP Handler Implementation
```go
// ✅ Correct - Extract and use tenant context
func (h *PropertyHandler) GetProperty(c *gin.Context) {
    propertyID, _ := domain.ParseID(c.Param("id"))
    tenantID := h.getTenantIDFromContext(c)
    
    property, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, tenantID)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    h.successResponse(c, property)
}

func (h *PropertyHandler) getTenantIDFromContext(c *gin.Context) domain.ID {
    if tenantID, exists := c.Get("tenant_id"); exists {
        if id, ok := tenantID.(string); ok {
            if parsed, err := domain.ParseID(id); err == nil {
                return parsed
            }
        }
    }
    return domain.ID{} // Empty ID will cause validation failure
}
```

## Monitoring and Maintenance

### 1. Tenant Metrics
```go
type TenantMetricsService struct {
    metricsCollector MetricsCollector
}

func (s *TenantMetricsService) CollectTenantMetrics(ctx context.Context, tenantID domain.ID) (*TenantMetrics, error) {
    return &TenantMetrics{
        TenantID: tenantID,
        Users: s.getUserMetrics(ctx, tenantID),
        Properties: s.getPropertyMetrics(ctx, tenantID),
        Storage: s.getStorageMetrics(ctx, tenantID),
        API: s.getAPIMetrics(ctx, tenantID),
        CollectedAt: time.Now().UTC(),
    }
}
```

### 2. Health Monitoring
- **Per-Tenant Health Checks**: Monitor tenant-specific resources
- **Resource Usage Tracking**: CPU, memory, storage per tenant
- **API Rate Limiting**: Per-tenant API quotas
- **Database Query Performance**: Tenant-specific query optimization

### 3. Maintenance Operations

#### Database Maintenance
```sql
-- Tenant-specific index optimization
CREATE INDEX CONCURRENTLY idx_properties_tenant_created 
ON properties (tenant_id, created_at) 
WHERE deleted_at IS NULL;

-- Tenant data archival
SELECT archive_tenant_data('tenant_id', '2023-01-01'::date);

-- Tenant storage cleanup
SELECT cleanup_tenant_files('tenant_id', '90 days'::interval);
```

#### Operational Monitoring
- **Tenant Onboarding Success Rate**: Track failed onboardings
- **Tenant Activity Monitoring**: Identify inactive tenants
- **Data Growth Tracking**: Monitor storage usage per tenant
- **Support Ticket Correlation**: Link issues to specific tenants

### 4. Scaling Considerations

#### Horizontal Scaling
- **Read Replicas**: Tenant-aware read routing
- **Sharding Strategy**: Tenant-based database sharding
- **Caching**: Tenant-specific cache namespaces

#### Performance Optimization
- **Index Strategy**: Tenant-first composite indexes
- **Query Optimization**: Tenant-specific query plans
- **Connection Pooling**: Tenant-aware connection management

This multi-tenancy architecture ensures strong data isolation, scalable operations, and comprehensive tenant lifecycle management while maintaining security and compliance requirements.