# Unified Tenant & Role Architecture Implementation Plan

**Date**: 2025-09-29
**Version**: 1.0
**Status**: Implementation Ready
**Authors**: System Architecture Team

## Executive Summary

This comprehensive implementation plan reconciles three architectural proposals to create a robust, scalable multi-tenant system with proper role management and user provisioning:

1. **SYSTEM_ADMIN_CROSS_TENANT_AND_ASYNC_USER_CREATION_PROPOSAL** (Already Partially Implemented)
2. **tenant_role_provisioning_strategy** (New Proposal)
3. **system_admin_cross_tenant_architecture** (New Proposal)
4. **Self-Service Agency Registration** (New Addition)

### Key Architectural Decisions

✅ **DECISION 1**: Implement hierarchical tenant architecture with dedicated System Tenant
✅ **DECISION 2**: Use template-based role provisioning for agency tenants
✅ **DECISION 3**: Enhance existing async user provisioning with role validation
✅ **DECISION 4**: Implement cross-tenant access control for system administrators
✅ **DECISION 5**: Add self-service agency registration with automated provisioning

## Current State Analysis

### What's Already Implemented

From the existing SYSTEM_ADMIN_CROSS_TENANT_AND_ASYNC_USER_CREATION_PROPOSAL:

#### ✅ Implemented Components
1. **Event-Driven Architecture**: NATS JetStream for async operations
2. **TenantCreatedEvent**: Basic event structure exists
3. **UserProvisioningService**: Handler exists but fails due to missing roles
4. **DataAccessMiddleware**: Basic tenant isolation implemented
5. **Activation Code Flow**: Security pattern designed

#### ❌ Missing/Broken Components
1. **Role Provisioning**: New tenants have zero roles
2. **System Tenant Separation**: System admins wrongly scoped to agency tenants
3. **Cross-Tenant Access**: No mechanism for system admin multi-tenant access
4. **User Creation Failure**: Provisioning fails due to missing agency_admin role

### Critical Issues to Address

```yaml
Priority 1 (Blocking Production):
  - Missing roles on tenant creation → User provisioning fails
  - System admins cannot access tenant metrics
  
Priority 2 (Architecture Debt):
  - System admins belong to agency tenants (wrong scope)
  - No cross-tenant access mechanism
  
Priority 3 (Scalability):
  - Manual role creation for each tenant
  - Inconsistent tenant state management
```

## Proposed Unified Architecture

### Architecture Overview

```mermaid
graph TB
    subgraph "Public Registration"
        REG[Self-Service<br/>Registration Flow]
        PLANS[Plan Selection<br/>starter, professional, enterprise]
        TEMPLATES[Template Selection<br/>real-estate, property-mgmt]
    end

    subgraph "System Tier"
        ST[System Tenant<br/>ID: 00000000-0000-0000-0000-000000000001]
        SA[System Admins]
        SR[System Roles<br/>platform_admin, support_admin]
    end

    subgraph "Agency Tier"
        AT1[Agency Tenant 1]
        AR1[Agency Roles<br/>agency_admin, agent, owner]
        AU1[Agency Users]

        AT2[Agency Tenant 2]
        AR2[Agency Roles<br/>agency_admin, agent, owner]
        AU2[Agency Users]
    end

    subgraph "Infrastructure"
        RT[Role Templates<br/>real-estate, property-mgmt]
        CTA[Cross-Tenant<br/>Access Control]
        EVT[Event Bus<br/>NATS]
        PROV[Automated<br/>Provisioning]
    end

    REG --> PROV
    PLANS --> RT
    TEMPLATES --> RT

    SA --> CTA
    CTA --> AT1
    CTA --> AT2

    RT --> AR1
    RT --> AR2

    ST --> SR
    AT1 --> AR1
    AT2 --> AR2

    PROV --> |TenantCreated| EVT
    EVT --> |TenantCreated| RT
    EVT --> |RolesProvisioned| AU1
    EVT --> |RolesProvisioned| AU2
```

### Component Architecture

| Component | Purpose | Status | Priority |
|-----------|---------|--------|----------|
| System Tenant | Houses platform administrators | 🆕 New | P1 |
| Role Templates | Standardized role sets per tenant type | 🆕 New | P1 |
| Role Provisioning Service | Auto-provision roles on tenant creation | 🆕 New | P1 |
| Cross-Tenant Access | Allow system admins to manage all tenants | 🆕 New | P2 |
| Enhanced User Provisioning | Fix existing service to handle roles | 🔧 Fix | P1 |
| Tenant Type Classification | Distinguish system vs agency tenants | 🆕 New | P1 |
| Self-Service Registration | Public agency registration flow | 🆕 New | P2 |
| Plan Management System | Subscription plan handling | 🆕 New | P3 |
| Registration Validation | Email, domain, fraud prevention | 🆕 New | P2 |

## Implementation Strategy

### Phase 1: Critical Fixes (Week 1-2) 🚨

**Goal**: Fix production-blocking issues

#### 1.1 Template-Based Role Provisioning

**Implementation Path**:
```go
// Step 1: Create Role Template Service
package services

type RoleTemplateService struct {
    roleRepo domain.RoleRepository
    logger   domain.Logger
}

type RoleTemplate struct {
    TemplateName string           // "real-estate"
    PlanType     string           // "starter", "professional"
    Roles        []RoleDefinition // Pre-defined roles
}

type RoleDefinition struct {
    Name        string
    Slug        string
    Category    string
    UIProfile   string
    Permissions []string
}

// Step 2: Integration with Tenant Creation
func (s *TenantService) CreateTenantExpress(ctx context.Context, req CreateTenantRequest) (*Tenant, error) {
    // 1. Create tenant (existing)
    tenant, err := s.createTenant(ctx, req)
    if err != nil {
        return nil, err
    }
    
    // 2. NEW: Provision roles immediately
    err = s.roleTemplateService.ProvisionRoles(ctx, tenant.ID, req.Template, req.PlanType)
    if err != nil {
        // Log but don't fail tenant creation
        s.logger.Error("Failed to provision roles", err)
    }
    
    // 3. Publish event (existing)
    event := NewTenantCreatedEvent(tenant, req.AdminEmail)
    s.eventBus.Publish(ctx, event)
    
    return tenant, nil
}
```

**Benefits**:
- ✅ Immediate fix for production issue
- ✅ No breaking changes
- ✅ Backward compatible

**Risks**:
- ⚠️ Synchronous operation might slow tenant creation
- **Mitigation**: Make async after initial fix

#### 1.2 Fix User Provisioning Service

**Implementation**:
```go
func (s *UserProvisioningService) HandleTenantCreated(ctx context.Context, event TenantCreatedEvent) error {
    // Enhanced error handling for missing roles
    agencyAdminRole, err := s.roleRepo.FindBySlug(ctx, event.TenantID, "agency_admin")
    if err != nil {
        // NEW: Check if roles need provisioning
        roleCount, _ := s.roleRepo.CountByTenant(ctx, event.TenantID)
        if roleCount == 0 {
            // Trigger role provisioning
            s.logger.Warn("No roles found for tenant, triggering provisioning", 
                domain.Field{Key: "tenant_id", Value: event.TenantID})
            
            // Provision roles and retry
            if err := s.roleTemplateService.ProvisionRoles(ctx, event.TenantID, "real-estate", "starter"); err != nil {
                return fmt.Errorf("failed to provision roles: %w", err)
            }
            
            // Retry role lookup
            agencyAdminRole, err = s.roleRepo.FindBySlug(ctx, event.TenantID, "agency_admin")
            if err != nil {
                return fmt.Errorf("agency_admin role not found after provisioning: %w", err)
            }
        } else {
            return fmt.Errorf("agency_admin role not found: %w", err)
        }
    }
    
    // Continue with user creation (existing code)
    return s.createAdminUser(ctx, event, agencyAdminRole)
}
```

### Phase 2: System Tenant Architecture (Week 3-4)

**Goal**: Proper separation of system vs agency operations

#### 2.1 Database Schema Evolution

```sql
-- Migration: 20250930000001_add_system_tenant_support.sql

-- Add tenant type classification
ALTER TABLE tenant.organizations 
ADD COLUMN tenant_type VARCHAR(20) DEFAULT 'agency' 
    CHECK (tenant_type IN ('system', 'agency', 'service')),
ADD COLUMN is_system_tenant BOOLEAN DEFAULT false,
ADD COLUMN cross_tenant_access_enabled BOOLEAN DEFAULT false;

-- Create system tenant
INSERT INTO tenant.organizations (
    id, name, slug, tenant_type, is_system_tenant, 
    cross_tenant_access_enabled, status, created_at
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    'MAAGI System Administration',
    'maagi-system',
    'system',
    true,
    true,
    'active',
    NOW()
) ON CONFLICT (id) DO NOTHING;

-- Cross-tenant access control
CREATE TABLE IF NOT EXISTS user_management.cross_tenant_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    source_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    target_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    access_type VARCHAR(50) NOT NULL,
    permissions JSONB,
    granted_by UUID NOT NULL REFERENCES user_management.users(id),
    granted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    UNIQUE(user_id, source_tenant_id, target_tenant_id)
);

CREATE INDEX idx_cross_tenant_user_source 
    ON user_management.cross_tenant_access(user_id, source_tenant_id);
```

#### 2.2 System Admin Migration

```go
// Migration service to move existing system admins
type SystemAdminMigrationService struct {
    userRepo   domain.UserRepository
    roleRepo   domain.RoleRepository
    tenantRepo domain.TenantRepository
    db         *gorm.DB
}

func (s *SystemAdminMigrationService) MigrateSystemAdmins(ctx context.Context) error {
    systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
    
    // Find all users with system_admin role
    var systemAdmins []User
    err := s.db.Table("user_management.users u").
        Joins("JOIN user_management.user_roles ur ON u.id = ur.user_id").
        Joins("JOIN user_management.roles r ON ur.role_id = r.id").
        Where("r.slug = ?", "system_admin").
        Find(&systemAdmins).Error
    
    if err != nil {
        return err
    }
    
    for _, admin := range systemAdmins {
        originalTenantID := admin.TenantID
        
        // Move to system tenant
        admin.TenantID = systemTenantID
        
        // Grant cross-tenant access to original tenant
        access := CrossTenantAccess{
            UserID:         admin.ID,
            SourceTenantID: systemTenantID,
            TargetTenantID: originalTenantID,
            AccessType:     "full_admin",
            IsActive:       true,
        }
        
        // Save changes in transaction
        err = s.db.Transaction(func(tx *gorm.DB) error {
            if err := tx.Save(&admin).Error; err != nil {
                return err
            }
            return tx.Create(&access).Error
        })
        
        if err != nil {
            s.logger.Error("Failed to migrate system admin", err)
        }
    }
    
    return nil
}
```

### Phase 3: Cross-Tenant Access Control (Week 5-6)

**Goal**: Enable system admins to manage multiple tenants

#### 3.1 Enhanced JWT Claims

```go
type EnhancedJWTClaims struct {
    UserID           string   `json:"user_id"`
    PrimaryTenantID  string   `json:"primary_tenant_id"`
    CurrentTenantID  string   `json:"current_tenant_id"`
    TenantType       string   `json:"tenant_type"` // "system" or "agency"
    IsSystemUser     bool     `json:"is_system_user"`
    CrossTenantAccess []string `json:"cross_tenant_access,omitempty"`
    UIProfile        string   `json:"ui_profile"`
    Permissions      []string `json:"permissions"`
    jwt.StandardClaims
}
```

#### 3.2 Tenant Context Switching

```go
type TenantContextService struct {
    userRepo         domain.UserRepository
    crossTenantRepo  domain.CrossTenantAccessRepository
    jwtService       JWTService
}

func (s *TenantContextService) SwitchTenant(
    ctx context.Context, 
    userID domain.ID, 
    targetTenantID domain.ID,
) (*AuthResponse, error) {
    // Verify user has cross-tenant access
    access, err := s.crossTenantRepo.FindAccess(ctx, userID, targetTenantID)
    if err != nil || !access.IsActive {
        return nil, ErrUnauthorized
    }
    
    // Generate new JWT with target tenant context
    claims := EnhancedJWTClaims{
        UserID:          userID.String(),
        PrimaryTenantID: access.SourceTenantID.String(),
        CurrentTenantID: targetTenantID.String(),
        TenantType:      "system",
        IsSystemUser:    true,
        // ... other claims
    }
    
    token, err := s.jwtService.GenerateToken(claims)
    if err != nil {
        return nil, err
    }
    
    return &AuthResponse{AccessToken: token}, nil
}
```

## Self-Service Agency Registration

### Overview

The self-service registration system enables potential agency customers to sign up directly without manual intervention, providing a streamlined onboarding experience that scales the business growth. This system integrates seamlessly with the existing tenant provisioning infrastructure while adding public-facing registration capabilities.

### Registration Flow Architecture

```mermaid
sequenceDiagram
    participant U as User/Agency
    participant UI as Registration UI
    participant API as Registration API
    participant V as Validation Service
    participant P as Payment Service
    participant TP as Tenant Provisioning
    participant RP as Role Provisioning
    participant E as Email Service
    participant NATS as Event Bus

    U->>UI: Visit registration page
    UI->>API: GET /api/v1/registration/plans
    API-->>UI: Available plans (starter, pro, enterprise)

    UI->>API: GET /api/v1/registration/templates
    API-->>UI: Available templates (real-estate, property-mgmt)

    U->>UI: Enter org details + email
    UI->>API: POST /api/v1/registration/validate-email
    API->>V: Check email availability
    V-->>API: Validation result

    UI->>API: POST /api/v1/registration/validate-organization
    API->>V: Check org name/domain
    V-->>API: Validation result

    U->>UI: Complete registration form
    UI->>API: POST /api/v1/registration/register

    Note over API: Start async registration process
    API->>NATS: Publish RegistrationRequestEvent
    API-->>UI: Registration accepted (pending activation)

    NATS->>TP: Process tenant creation
    TP->>RP: Provision roles using template
    RP->>E: Send activation email

    E->>U: Activation email with secure link
    U->>UI: Click activation link
    UI->>API: POST /api/v1/auth/activate
    API-->>UI: Account activated + login
```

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

### API Endpoints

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

```go
func (h *RegistrationHandler) GetAvailableTemplates(c *gin.Context) {
    templates, err := h.templateService.GetPublicTemplates(c.Request.Context())
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to fetch templates"})
        return
    }

    c.JSON(200, gin.H{
        "templates": templates,
        "default_template": "real-estate",
    })
}
```

#### 3. POST /api/v1/registration/validate-email
Validates email availability and format.

```go
func (h *RegistrationHandler) ValidateEmail(c *gin.Context) {
    var req struct {
        Email string `json:"email" validate:"required,email"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    // Check email format, domain, and availability
    result, err := h.validationService.ValidateEmail(c.Request.Context(), req.Email)
    if err != nil {
        c.JSON(500, gin.H{"error": "Validation failed"})
        return
    }

    c.JSON(200, result)
}
```

#### 4. POST /api/v1/registration/validate-organization
Validates organization name and domain availability.

```go
func (h *RegistrationHandler) ValidateOrganization(c *gin.Context) {
    var req struct {
        Name string `json:"organization_name" validate:"required,min=2,max=100"`
        Slug string `json:"organization_slug" validate:"required,slug"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    // Check organization name and slug availability
    result, err := h.validationService.ValidateOrganization(c.Request.Context(), req.Name, req.Slug)
    if err != nil {
        c.JSON(500, gin.H{"error": "Validation failed"})
        return
    }

    c.JSON(200, result)
}
```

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

### Self-Registration Service Implementation

```go
package services

type SelfRegistrationService struct {
    tenantService       *TenantService
    userService         *UserService
    roleTemplateService *RoleTemplateService
    planService         *PlanService
    emailService        *EmailService
    eventBus            *EventBus
    logger              domain.Logger
}

func (s *SelfRegistrationService) StartRegistration(ctx context.Context, req *RegistrationRequest) (string, error) {
    registrationID := uuid.New()

    // Create registration record for tracking
    registration := &domain.Registration{
        ID:              registrationID,
        Status:          "pending",
        RequestData:     req,
        CreatedAt:       time.Now(),
        ExpiresAt:       time.Now().Add(24 * time.Hour),
    }

    if err := s.registrationRepo.Create(ctx, registration); err != nil {
        return "", fmt.Errorf("failed to create registration: %w", err)
    }

    // Publish async event for processing
    event := &domain.RegistrationRequestEvent{
        RegistrationID: registrationID,
        RequestData:    req,
        Timestamp:      time.Now(),
    }

    if err := s.eventBus.Publish(ctx, "registration.requested", event); err != nil {
        return "", fmt.Errorf("failed to publish registration event: %w", err)
    }

    return registrationID.String(), nil
}

func (s *SelfRegistrationService) ProcessRegistration(ctx context.Context, event *domain.RegistrationRequestEvent) error {
    req := event.RequestData

    // Step 1: Create tenant
    tenant, err := s.tenantService.CreateTenantExpress(ctx, CreateTenantRequest{
        Name:         req.OrganizationName,
        Slug:         req.OrganizationSlug,
        TenantType:   "agency",
        Template:     req.TemplateType,
        PlanType:     req.PlanType,
        AdminEmail:   req.AdminEmail,
        Country:      req.Country,
        TimeZone:     req.TimeZone,
        Source:       "self_registration",
    })
    if err != nil {
        return s.handleRegistrationError(ctx, event.RegistrationID, "tenant_creation_failed", err)
    }

    // Step 2: Provision roles (automatic via existing system)
    // This happens in the TenantCreatedEvent handler

    // Step 3: Create admin user with activation code
    activationCode := s.generateSecureActivationCode()

    adminUser, err := s.userService.CreatePendingUser(ctx, CreateUserRequest{
        TenantID:        tenant.ID,
        Email:          req.AdminEmail,
        FirstName:      req.AdminFirstName,
        LastName:       req.AdminLastName,
        Phone:          req.AdminPhone,
        RoleSlug:       "agency_admin",
        ActivationCode: activationCode,
        Language:       req.PreferredLanguage,
        Source:         "self_registration",
    })
    if err != nil {
        return s.handleRegistrationError(ctx, event.RegistrationID, "user_creation_failed", err)
    }

    // Step 4: Setup subscription if paid plan
    if req.PlanType != "starter" {
        subscriptionID, err := s.planService.CreateSubscription(ctx, CreateSubscriptionRequest{
            TenantID:      tenant.ID,
            PlanType:      req.PlanType,
            BillingPeriod: req.BillingPeriod,
            PromoCode:     req.PromoCode,
        })
        if err != nil {
            s.logger.Error("Failed to create subscription", err,
                domain.Field{Key: "tenant_id", Value: tenant.ID.String()})
            // Don't fail registration for subscription issues
        } else {
            tenant.SubscriptionID = &subscriptionID
        }
    }

    // Step 5: Send activation email
    err = s.emailService.SendActivationEmail(ctx, EmailRequest{
        To:             req.AdminEmail,
        TemplateID:     "agency_activation",
        ActivationCode: activationCode,
        TenantName:     req.OrganizationName,
        AdminName:      fmt.Sprintf("%s %s", req.AdminFirstName, req.AdminLastName),
        Language:       req.PreferredLanguage,
    })
    if err != nil {
        return s.handleRegistrationError(ctx, event.RegistrationID, "email_failed", err)
    }

    // Step 6: Update registration status
    err = s.registrationRepo.UpdateStatus(ctx, event.RegistrationID, "completed", map[string]interface{}{
        "tenant_id":       tenant.ID.String(),
        "admin_user_id":   adminUser.ID.String(),
        "activation_code": activationCode,
        "completed_at":    time.Now(),
    })
    if err != nil {
        s.logger.Error("Failed to update registration status", err)
    }

    // Step 7: Publish completion event for analytics
    completionEvent := &domain.RegistrationCompletedEvent{
        RegistrationID: event.RegistrationID,
        TenantID:       tenant.ID,
        AdminUserID:    adminUser.ID,
        PlanType:       req.PlanType,
        TemplateType:   req.TemplateType,
        Source:         "self_registration",
        Metadata:       s.extractAnalyticsMetadata(req),
        CompletedAt:    time.Now(),
    }

    if err := s.eventBus.Publish(ctx, "registration.completed", completionEvent); err != nil {
        s.logger.Error("Failed to publish completion event", err)
    }

    return nil
}

func (s *SelfRegistrationService) handleRegistrationError(ctx context.Context, registrationID uuid.UUID, errorType string, err error) error {
    s.logger.Error("Registration failed", err,
        domain.Field{Key: "registration_id", Value: registrationID.String()},
        domain.Field{Key: "error_type", Value: errorType})

    updateErr := s.registrationRepo.UpdateStatus(ctx, registrationID, "failed", map[string]interface{}{
        "error_type":    errorType,
        "error_message": err.Error(),
        "failed_at":     time.Now(),
    })
    if updateErr != nil {
        s.logger.Error("Failed to update registration status", updateErr)
    }

    return fmt.Errorf("registration failed at %s: %w", errorType, err)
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

### Integration with Existing Infrastructure

The self-service registration integrates seamlessly with the existing tenant and user provisioning infrastructure:

#### Reuse Existing Components
- **Role Templates**: Same template system for automated role provisioning
- **Event Bus**: NATS JetStream for async processing
- **User Provisioning**: Enhanced existing UserProvisioningService
- **Email Service**: Existing email infrastructure with new templates
- **Tenant Creation**: Existing TenantService with registration flag

#### Database Schema Extensions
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

### Analytics & Success Metrics

#### Registration Funnel Tracking
```go
type RegistrationAnalytics struct {
    analytics *AnalyticsService
}

func (r *RegistrationAnalytics) TrackFunnelStep(ctx context.Context, step string, metadata map[string]interface{}) {
    event := analytics.Event{
        Name:       "registration_funnel",
        Properties: map[string]interface{}{
            "step":           step,
            "timestamp":      time.Now(),
            "session_id":     metadata["session_id"],
            "utm_source":     metadata["utm_source"],
            "utm_campaign":   metadata["utm_campaign"],
            "utm_medium":     metadata["utm_medium"],
        },
    }

    r.analytics.Track(ctx, event)
}

// Track key funnel steps:
// 1. landing_page_view
// 2. plan_selection
// 3. form_started
// 4. email_validated
// 5. org_validated
// 6. form_submitted
// 7. registration_completed
// 8. activation_completed
```

#### Conversion Metrics
- **Registration Conversion Rate**: Visitors → Completed registrations
- **Activation Rate**: Registrations → Activated accounts
- **Time to Activation**: Registration → First login
- **Plan Selection Distribution**: Starter vs Professional vs Enterprise
- **Template Popularity**: Real-estate vs Property-management
- **Geographic Distribution**: Registration by country/region
- **Fraud Detection Rate**: Blocked registrations / Total attempts

### Payment Integration Points

#### Stripe Integration for Paid Plans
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

    // Calculate pricing based on billing period
    var price decimal.Decimal
    if req.BillingPeriod == "yearly" {
        price = plan.YearlyPrice
    } else {
        price = plan.MonthlyPrice
    }

    // Apply promo code if provided
    if req.PromoCode != "" {
        discountedPrice, err := p.applyPromoCode(ctx, price, req.PromoCode)
        if err == nil {
            price = discountedPrice
        }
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

#### Payment Webhook Handling
```go
func (h *PaymentWebhookHandler) HandleStripeWebhook(c *gin.Context) {
    payload, err := ioutil.ReadAll(c.Request.Body)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid payload"})
        return
    }

    event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), h.webhookSecret)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid signature"})
        return
    }

    switch event.Type {
    case "invoice.payment_succeeded":
        h.handlePaymentSucceeded(event.Data.Object)
    case "invoice.payment_failed":
        h.handlePaymentFailed(event.Data.Object)
    case "customer.subscription.deleted":
        h.handleSubscriptionCanceled(event.Data.Object)
    case "trial_will_end":
        h.handleTrialEnding(event.Data.Object)
    }

    c.JSON(200, gin.H{"received": true})
}
```

## Comparison Matrix

### Architectural Approaches

| Approach | Pros | Cons | Recommendation |
|----------|------|------|----------------|
| **Template-Based Role Provisioning** | • Immediate fix<br>• Clean implementation<br>• Extensible<br>• Plan-based flexibility | • Storage duplication<br>• Template maintenance | ✅ **IMPLEMENT** |
| **Global Role Inheritance** | • Storage efficient<br>• Centralized updates<br>• Automatic inheritance | • Complex queries<br>• Migration difficulty<br>• Permission conflicts | ❌ Avoid |
| **Copy-on-Write Roles** | • Simple implementation<br>• Full isolation<br>• Easy customization | • Storage overhead<br>• Synchronization issues<br>• Drift potential | ❌ Avoid |
| **System Tenant Architecture** | • Clean separation<br>• Proper scoping<br>• Security compliance<br>• Scalable | • Migration complexity<br>• Frontend changes<br>• Testing overhead | ✅ **IMPLEMENT** |
| **Enhanced Async User Creation** | • Already partially done<br>• Event-driven<br>• Secure activation | • Email dependency<br>• Async complexity | ✅ **ENHANCE** |

## Risk Analysis

### Technical Risks

| Risk | Impact | Likelihood | Mitigation | Owner |
|------|--------|------------|------------|-------|
| Migration fails for existing tenants | High | Medium | • Backfill script<br>• Manual override<br>• Gradual rollout | Backend Team |
| System tenant creation conflicts | High | Low | • Idempotent migrations<br>• Conflict resolution | DevOps |
| Role template misconfiguration | Medium | Medium | • Validation layer<br>• Template versioning<br>• Rollback capability | Product Team |
| Cross-tenant access abuse | High | Low | • Audit logging<br>• Rate limiting<br>• MFA requirement | Security Team |
| Performance degradation | Medium | Low | • Caching layer<br>• Query optimization<br>• Load testing | Performance Team |

### Business Risks

| Risk | Impact | Mitigation |
|------|--------|------------|
| Tenant onboarding delays | Revenue loss | Automated provisioning with fallbacks |
| System admin visibility gaps | Support inefficiency | Phased rollout with monitoring |
| Role customization limitations | Customer dissatisfaction | Flexible template system |

## Implementation Roadmap

### Milestone Timeline

```mermaid
gantt
    title Implementation Roadmap
    dateFormat  YYYY-MM-DD
    section Phase 1 - Critical Fixes
    Role Templates Design       :2025-10-01, 3d
    Role Provisioning Service   :2025-10-04, 4d
    Fix User Provisioning       :2025-10-08, 2d
    Integration Testing         :2025-10-10, 2d

    section Phase 2 - System Architecture
    Database Schema Updates     :2025-10-14, 2d
    System Tenant Creation      :2025-10-16, 2d
    Admin Migration Service     :2025-10-18, 3d
    Testing & Validation        :2025-10-21, 2d

    section Phase 3 - Cross-Tenant
    JWT Enhancement            :2025-10-24, 2d
    Context Switching API      :2025-10-26, 3d
    Frontend Integration       :2025-10-29, 4d
    E2E Testing               :2025-11-02, 3d

    section Phase 4 - Self-Registration
    Registration API Design    :2025-11-06, 2d
    Validation Services        :2025-11-08, 3d
    Payment Integration        :2025-11-11, 3d
    Security & Anti-fraud      :2025-11-14, 2d
    Registration Frontend      :2025-11-16, 4d
    Testing & Validation       :2025-11-20, 3d

    section Phase 5 - Production
    Staging Deployment        :2025-11-24, 2d
    Performance Testing       :2025-11-26, 2d
    Production Rollout        :2025-11-28, 3d
    Monitoring & Support      :2025-12-01, 5d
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

#### Week 5-6: Integration (40 hours)
```yaml
Backend Tasks (16h):
  - Context switching API: 8h
  - Audit logging: 4h
  - Performance optimization: 4h

Frontend Tasks (16h):
  - Tenant switcher component: 8h
  - Permission updates: 4h
  - Dashboard modifications: 4h

Testing & Documentation (8h):
  - E2E test suite: 4h
  - Documentation: 2h
  - Security review: 2h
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

#### Week 9-10: Payment & Frontend (40 hours)
```yaml
Payment Integration (16h):
  - Stripe subscription setup: 6h
  - Payment webhook handling: 4h
  - Plan management system: 4h
  - Billing integration tests: 2h

Frontend Development (20h):
  - Registration UI components: 8h
  - Multi-step form with validation: 6h
  - Plan selection interface: 4h
  - Email verification flow: 2h

Database & Schema (4h):
  - Registration tracking tables: 2h
  - Plan configuration tables: 2h
```

#### Week 11-12: Analytics & Production (40 hours)
```yaml
Analytics Implementation (12h):
  - Registration funnel tracking: 4h
  - Conversion metrics setup: 4h
  - Business intelligence dashboard: 4h

Production Readiness (16h):
  - Performance testing: 6h
  - Security audit: 4h
  - Load testing registration flow: 4h
  - Monitoring & alerting: 2h

Documentation & Training (12h):
  - API documentation updates: 4h
  - Operations runbooks: 4h
  - Support team training: 4h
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
```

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

## Recommendations

### Immediate Actions (This Week)

1. **✅ IMPLEMENT**: Template-based role provisioning
   - Fastest path to fix production issues
   - Low risk, high impact
   - Can be done independently

2. **✅ FIX**: User provisioning service error handling
   - Add defensive checks for missing roles
   - Implement retry logic
   - Add comprehensive logging

3. **✅ TEST**: Integration test suite updates
   - Add role provisioning validation
   - Test user creation flow
   - Verify event processing

### Short-term (Next 2 Weeks)

1. **✅ DESIGN**: System tenant architecture
   - Define clear boundaries
   - Plan migration strategy
   - Update security model

2. **✅ IMPLEMENT**: Cross-tenant access foundation
   - Database schema updates
   - Basic access control
   - Audit logging

### Long-term (Next Month)

1. **✅ ENHANCE**: Full cross-tenant capabilities
   - Context switching UI
   - Advanced permissions
   - Performance optimization

2. **✅ IMPLEMENT**: Self-service registration
   - Public registration API
   - Payment integration
   - Security and fraud prevention
   - Analytics and tracking

3. **✅ OPTIMIZE**: System scalability
   - Caching layer
   - Query optimization
   - Load testing

## Conclusion

This unified implementation plan addresses all critical issues while building a robust, scalable architecture:

### ✅ Immediate Benefits
- **Fixes production issues**: Role provisioning ensures user creation works
- **Maintains compatibility**: No breaking changes to existing systems
- **Improves reliability**: Comprehensive error handling and retry logic

### ✅ Long-term Benefits
- **Proper architecture**: Clean separation of system vs agency concerns
- **Scalability**: Template-based approach scales to thousands of tenants
- **Security**: Proper access control and audit trails
- **Maintainability**: Clear boundaries and well-defined responsibilities
- **Business growth**: Self-service registration enables rapid customer acquisition
- **Revenue optimization**: Integrated payment system with multiple plan tiers
- **Operational efficiency**: Automated provisioning reduces manual overhead

### 🎯 Final Recommendation

**Proceed with Phase 1 immediately** to address production issues, then systematically implement Phases 2-4 for comprehensive architectural improvements including self-service registration. This approach balances immediate technical needs with strategic business growth objectives while minimizing risk.

**Key Implementation Priorities**:
1. **Phase 1 (Weeks 1-2)**: Fix critical tenant/role provisioning issues
2. **Phase 2 (Weeks 3-4)**: Implement system tenant architecture
3. **Phase 3 (Weeks 5-6)**: Add cross-tenant access capabilities
4. **Phase 4 (Weeks 7-12)**: Deploy self-service registration with payment integration
5. **Phase 5 (Weeks 13-14)**: Production rollout with full monitoring

The self-service registration capability will provide immediate business value through automated customer acquisition while leveraging the robust infrastructure built in earlier phases.

---

**Approval Checklist**:
- [ ] Technical Architecture Review
- [ ] Security Team Approval
- [ ] Product Owner Sign-off
- [ ] DevOps Capacity Planning
- [ ] QA Test Strategy Approval
- [ ] Documentation Review
- [ ] Payment Integration Review (Stripe/Billing Team)
- [ ] Legal Review (Terms of Service/Privacy Policy)
- [ ] Marketing Team Alignment (Registration Flow/Plans)
- [ ] Support Team Training Plan